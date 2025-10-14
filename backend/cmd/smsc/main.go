package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/smsc/internal/config"
	"github.com/example/smsc/internal/core"
	"github.com/example/smsc/internal/firewall"
	"github.com/example/smsc/internal/protocol"
	"github.com/example/smsc/internal/sce"
	"github.com/example/smsc/internal/sdp"
	"github.com/example/smsc/internal/security"
)

func main() {
	cfg := loadConfiguration()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pipeline := core.NewPipeline(cfg.Pipeline.QueueCapacity, cfg.Pipeline.Workers)

	fw := firewall.NewPolicyEngine()
	fw.UpdateRules([]firewall.Rule{{
		ID:        "default-allow",
		Name:      "Allow all",
		Priority:  100,
		Action:    firewall.ActionAllow,
		CreatedAt: time.Now(),
	}})
	pipeline.Use(fw)

	rateLimiter := security.NewRateLimiter(cfg.Multi.DefaultTPSLimit, time.Second)
	pipeline.Use(rateLimiter)

	dispatcher := core.NewDispatcher(pipeline)
	dispatcher.RegisterAdapter(core.ProtocolHTTP, core.NewHTTPAdapter("http://localhost:8081/callback"))

	httpConnector := protocol.NewHTTPConnector("http-ingress", cfg.HTTP.ListenAddr)
	dispatcher.RegisterConnector(httpConnector)
	dispatcher.RegisterConnector(protocol.NewSMPPConnector("smpp-ingress", cfg.SMPP.ListenAddr))
	dispatcher.RegisterConnector(protocol.NewSIGTRANConnector("sigtran-ingress"))
	dispatcher.RegisterConnector(protocol.NewUSSDGatewayConnector("ussd-gateway"))

	go func() {
		if err := dispatcher.Start(ctx); err != nil {
			log.Fatalf("dispatcher error: %v", err)
		}
	}()

	sceEngine := sce.NewEngine()
	sceEngine.RegisterTemplate(sce.Template{ID: "sms-router", Name: "SMS Router", Description: "Route SMS to workflow", Protocol: core.ProtocolHTTP, CreatedAt: time.Now()})
	if _, err := sceEngine.Deploy("sms-router", "tenant-default"); err != nil {
		log.Printf("sce deploy failed: %v", err)
	}

	sdpOrchestrator := sdp.NewOrchestrator()
	sdpOrchestrator.RegisterWorkflow(sdp.Workflow{ID: "wf-default", TenantID: "tenant-default", Steps: []sdp.WorkflowStep{{Name: "validate", Timeout: 100 * time.Millisecond}}, CreatedAt: time.Now()})

	// handle signals
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	<-sigs

	log.Println("shutting down...")
	cancel()
	dispatcher.Stop()
}

func loadConfiguration() *config.Config {
	cfgPath := os.Getenv("SMSC_CONFIG")
	if cfgPath == "" {
		return &config.Config{
			HTTP:     config.ProtocolConfig{ListenAddr: ":9500"},
			HTTPS:    config.ProtocolConfig{ListenAddr: ":9501", TLS: true},
			SMPP:     config.ProtocolConfig{ListenAddr: ":2776"},
			SIGTRAN:  config.ProtocolConfig{ListenAddr: ":2905"},
			USSD:     config.ProtocolConfig{ListenAddr: ":9090"},
			Pipeline: config.PipelineConfig{TargetTPS: 100000, Workers: 512, QueueCapacity: 1024 * 128},
			Multi:    config.MultiTenantConfig{Enabled: true, DefaultTPSLimit: 100000, DefaultQueueDepth: 1000},
			Firewall: config.FirewallConfig{Enabled: true, ContentFilter: true, RateLimit: true, GeoIP: true, AnomalyDetect: true},
			SCE:      config.ServiceCreationConfig{Enabled: true, TemplatePath: "./templates", SandboxTTL: time.Hour},
			SDP:      config.SDPConfig{Enabled: true, WorkflowQueue: 2048, Timeout: time.Second},
		}
	}
	return config.MustLoad(cfgPath)
}
