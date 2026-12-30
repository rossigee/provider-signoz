/*
Copyright 2024 The Crossplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/alecthomas/kingpin/v2"
	xpcontroller "github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/feature"
	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"
	"github.com/crossplane/crossplane-runtime/v2/pkg/ratelimiter"
	"github.com/rossigee/provider-signoz/apis"
	alertv1beta1 "github.com/rossigee/provider-signoz/apis/alert/v1beta1"
	channelv1beta1 "github.com/rossigee/provider-signoz/apis/channel/v1beta1"
	dashboardv1beta1 "github.com/rossigee/provider-signoz/apis/dashboard/v1beta1"
	"github.com/rossigee/provider-signoz/internal/breaker"
	"github.com/rossigee/provider-signoz/internal/clients"
	"github.com/rossigee/provider-signoz/internal/controller"
	"github.com/rossigee/provider-signoz/internal/controller/providerconfig"
	"github.com/rossigee/provider-signoz/internal/tracing"
	"github.com/rossigee/provider-signoz/internal/version"
	apimachineryruntime "k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/leaderelection/resourcelock"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
	metricserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/crossplane/crossplane-runtime/v2/pkg/statemetrics"
)

func main() {
	var (
		app = kingpin.New(filepath.Base(os.Args[0]), "SigNoz support for Crossplane.").DefaultEnvars()

		debug        = app.Flag("debug", "Run with debug logging.").Short('d').Bool()
		syncInterval = app.Flag("sync", "Controller manager sync interval").Short('s').Default("1h").Duration()

		leaderElection          = app.Flag("leader-election", "Use leader election for the controller manager.").Short('l').Default("false").Envar("LEADER_ELECTION").Bool()
		leaderElectionNamespace = app.Flag("leader-election-namespace", "Namespace in which to create the leader election configmap.").Default("crossplane-system").Envar("LEADER_ELECTION_NAMESPACE").String()

		pollInterval             = app.Flag("poll", "Poll interval controls how often an individual resource should be checked for drift.").Default("10m").Duration()
		maxReconcileRate         = app.Flag("max-reconcile-rate", "The global maximum rate per second at which resources may checked for drift from the desired state.").Default("10").Int()
		enableManagementPolicies = app.Flag("enable-management-policies", "Enable support for Management Policies.").Default("false").Envar("ENABLE_MANAGEMENT_POLICIES").Bool()

		// Credentials defence-in-depth knobs. Default behaviour matches the
		// values agreed in the design plan (min API key length 8, breaker
		// window 60s / threshold 5 / cooldown 5m).
		minAPIKeyLength         = app.Flag("min-api-key-length", "Reject Signoz API keys shorter than this many characters.").Default("8").Int()
		authFailureWindow       = app.Flag("auth-failure-window", "Sliding window over which consecutive auth failures are counted by the upstream breaker.").Default("60s").Duration()
		authFailureThreshold    = app.Flag("auth-failure-threshold", "Number of consecutive auth failures within the window that trip the breaker.").Default("5").Int()
		authFailureCooldown     = app.Flag("auth-failure-cooldown", "Duration the breaker stays open after tripping before allowing a probe.").Default("5m").Duration()
		probeConnTimeout        = app.Flag("probe-conn-timeout", "Per-attempt timeout for ProviderConfig credentials probe.").Default("10s").Duration()
		pollStateMetricInterval = app.Flag("poll-state-metric", "State metric recording interval").Default("5s").Duration()
		metricsBindAddress      = app.Flag("metrics-bind-address", "The address the metrics endpoint binds to.").Default(":8080").String()
	)

	kingpin.MustParse(app.Parse(os.Args[1:]))

	zl := zap.New(zap.UseDevMode(*debug))
	log := logging.NewLogrLogger(zl.WithName("provider-signoz"))

	shutdownTracing := tracing.Init("provider-signoz")
	defer shutdownTracing(context.Background())

	// Always set the controller-runtime logger (prevents the "log.SetLogger was never called"
	// stack from priorityqueue etc at startup). Use V(1) in non-debug to limit verbosity.
	if *debug {
		ctrl.SetLogger(zl)
	} else {
		ctrl.SetLogger(zl.V(1))
	}

	// Log startup information with build and configuration details
	log.Info("Provider starting up",
		"provider", "provider-signoz",
		"version", version.Version,
		"go-version", runtime.Version(),
		"platform", runtime.GOOS+"/"+runtime.GOARCH,
		"sync-interval", syncInterval.String(),
		"poll-interval", pollInterval.String(),
		"max-reconcile-rate", *maxReconcileRate,
		"leader-election", *leaderElection,
		"leader-election-namespace", *leaderElectionNamespace,
		"management-policies", *enableManagementPolicies,
		"min-api-key-length", *minAPIKeyLength,
		"auth-failure-window", authFailureWindow.String(),
		"auth-failure-threshold", *authFailureThreshold,
		"auth-failure-cooldown", authFailureCooldown.String(),
		"probe-conn-timeout", probeConnTimeout.String(),
		"debug-mode", *debug)

	log.Debug("Detailed startup configuration",
		"sync-interval", syncInterval.String(),
		"poll-interval", pollInterval.String(),
		"max-reconcile-rate", *maxReconcileRate)

	s := apimachineryruntime.NewScheme()
	if err := scheme.AddToScheme(s); err != nil {
		log.Info("Cannot add k8s types to scheme", "error", err)
		os.Exit(1)
	}
	if err := apis.AddToScheme(s); err != nil {
		log.Info("Cannot add SigNoz APIs to scheme", "error", err)
		os.Exit(1)
	}

	cfg, err := ctrl.GetConfig()
	if err != nil {
		log.Info("Cannot get config", "error", err)
		os.Exit(1)
	}

	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Cache: cache.Options{
			SyncPeriod: syncInterval,
		},

		// controller-runtime uses both ConfigMaps and Leases for leader
		// election by default. Leases expire after 15 seconds, with a
		// 10 second renewal deadline. We've observed leader loss due to
		// renewal deadlines being exceeded when under high load - i.e.
		// hundreds of reconciles per second and ~200rps to the API
		// server. Switching to Leases only and longer leases appears to
		// alleviate this.
		Scheme:                     s,
		LeaderElection:             *leaderElection,
		LeaderElectionID:           "crossplane-leader-election-provider-signoz",
		LeaderElectionResourceLock: resourcelock.LeasesResourceLock,
		LeaderElectionNamespace:    *leaderElectionNamespace,
		LeaseDuration:              func() *time.Duration { d := 60 * time.Second; return &d }(),
		RenewDeadline:              func() *time.Duration { d := 50 * time.Second; return &d }(),
		Metrics: metricserver.Options{
			BindAddress: *metricsBindAddress,
		},
	})
	if err != nil {
		log.Info("Cannot create manager", "error", err)
		os.Exit(1)
	}

	mrStateMetrics := statemetrics.NewMRStateMetrics()
	metrics.Registry.MustRegister(mrStateMetrics)

	mo := xpcontroller.MetricOptions{
		PollStateMetricInterval: *pollStateMetricInterval,
		MRStateMetrics:          mrStateMetrics,
	}

	o := xpcontroller.Options{
		Logger:                  log,
		MaxConcurrentReconciles: *maxReconcileRate,
		PollInterval:            *pollInterval,
		GlobalRateLimiter:       ratelimiter.NewGlobal(*maxReconcileRate),
		Features:                &feature.Flags{},
		MetricOptions:           &mo,
	}

	// Wire credentials-defence knobs into the clients package so every
	// client.GetConfig() and Client.doRequest() observe them.
	clients.SetMinAPIKeyLength(*minAPIKeyLength)
	clients.SetAuthBreaker(breaker.New(*authFailureThreshold, *authFailureWindow, *authFailureCooldown))
	log.Info("Credential hardening configured",
		"min-api-key-length", *minAPIKeyLength,
		"auth-failure-window", authFailureWindow.String(),
		"auth-failure-threshold", *authFailureThreshold,
		"auth-failure-cooldown", authFailureCooldown.String(),
		"probe-conn-timeout", probeConnTimeout.String())

	if *enableManagementPolicies {
		o.Features.Enable(feature.EnableBetaManagementPolicies)
		log.Info("Management policies feature enabled")
	}

	pcCfg := providerconfig.ReconcilerConfig{
		Logger:        zl,
		ConnTimeout:   *probeConnTimeout,
		BackoffPolicy: clients.DefaultBackoffPolicy,
		NowFn:         time.Now,
	}
	kingpin.FatalIfError(controller.SetupWithPCConfig(mgr, o, pcCfg), "Cannot setup controllers")

	kingpin.FatalIfError(mgr.Add(statemetrics.NewMRStateRecorder(mgr.GetClient(), o.Logger, o.MetricOptions.MRStateMetrics, &alertv1beta1.AlertList{}, o.MetricOptions.PollStateMetricInterval)), "Cannot register state metrics for Alert")
	kingpin.FatalIfError(mgr.Add(statemetrics.NewMRStateRecorder(mgr.GetClient(), o.Logger, o.MetricOptions.MRStateMetrics, &channelv1beta1.NotificationChannelList{}, o.MetricOptions.PollStateMetricInterval)), "Cannot register state metrics for NotificationChannel")
	kingpin.FatalIfError(mgr.Add(statemetrics.NewMRStateRecorder(mgr.GetClient(), o.Logger, o.MetricOptions.MRStateMetrics, &dashboardv1beta1.DashboardList{}, o.MetricOptions.PollStateMetricInterval)), "Cannot register state metrics for Dashboard")

	kingpin.FatalIfError(mgr.AddHealthzCheck("healthz", healthz.Ping), "Cannot add health check")
	kingpin.FatalIfError(mgr.AddReadyzCheck("readyz", healthz.Ping), "Cannot add ready check")

	// Start the manager
	log.Info("Starting controller manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		log.Info("Cannot start controller manager", "error", err)
		os.Exit(1)
	}
}
