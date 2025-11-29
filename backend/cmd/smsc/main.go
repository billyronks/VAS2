package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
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

	pipeline.Use(security.NewFlexProfiler(cfg.Flex.DeploymentModes, cfg.Flex.PaymentOptions, cfg.Flex.ServiceTiers))

	dispatcher := core.NewDispatcher(pipeline)

	omniAdapter := core.NewHTTPAdapter("http://localhost:8081/omnichannel")
	httpAdapter := core.NewHTTPAdapter("http://localhost:8081/callback")
	voiceAdapter := core.NewHTTPAdapter("http://localhost:8081/voice")

	dispatcher.RegisterAdapter(core.ProtocolHTTP, httpAdapter)
	dispatcher.RegisterAdapter(core.ProtocolHTTPS, httpAdapter)
	dispatcher.RegisterAdapter(core.ProtocolSMPP, httpAdapter)

	for _, proto := range []core.MessageProtocol{core.ProtocolXMPP, core.ProtocolWhatsApp, core.ProtocolInstagram, core.ProtocolTelegram, core.ProtocolMessenger, core.ProtocolViber, core.ProtocolRCS} {
		dispatcher.RegisterAdapter(proto, omniAdapter)
	}
	dispatcher.RegisterAdapter(core.ProtocolSIGTRAN, voiceAdapter)
	dispatcher.RegisterAdapter(core.ProtocolVoiceCDR, voiceAdapter)

	httpConnector := protocol.NewHTTPConnector("http-ingress", cfg.HTTP.ListenAddr)
	dispatcher.RegisterConnector(httpConnector)
	dispatcher.RegisterConnector(protocol.NewSMPPConnector("smpp-ingress", cfg.SMPP.ListenAddr))
	dispatcher.RegisterConnector(protocol.NewSIGTRANConnector("sigtran-ingress"))
	dispatcher.RegisterConnector(protocol.NewXMPPConnector("xmpp-core"))

	for channel := range cfg.OTT {
		if proto, ok := core.ParseProtocol(channel); ok {
			name := strings.ToLower(channel) + "-webhook"
			dispatcher.RegisterConnector(protocol.NewOTTConnector(name, proto))
		}
	}
	dispatcher.RegisterConnector(protocol.NewVoiceCDRConnector("voice-cdr-ingest"))

	go func() {
		if err := dispatcher.Start(ctx); err != nil {
			log.Fatalf("dispatcher error: %v", err)
		}
	}()

	sceEngine := sce.NewEngine()
	sceEngine.RegisterTemplate(sce.Template{ID: "omni-campaign", Name: "Omnichannel Campaign", Description: "Route OTT and XMPP traffic", Protocol: core.ProtocolXMPP, CreatedAt: time.Now()})
	sceEngine.RegisterTemplate(sce.Template{ID: "voice-cdr", Name: "Voice CDR Ingestion", Description: "Post-process wholesale CDR batches", Protocol: core.ProtocolVoiceCDR, CreatedAt: time.Now()})
	if _, err := sceEngine.Deploy("omni-campaign", "tenant-default"); err != nil {
		log.Printf("sce deploy failed: %v", err)
	}

	sdpOrchestrator := sdp.NewOrchestrator()
	sdpOrchestrator.RegisterWorkflow(sdp.Workflow{ID: "wf-omni", TenantID: "tenant-default", Steps: []sdp.WorkflowStep{{Name: "validate", Timeout: 100 * time.Millisecond}, {Name: "ucaas-enrich", Timeout: 150 * time.Millisecond}}, CreatedAt: time.Now()})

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
			HTTP:    config.ProtocolConfig{ListenAddr: ":9500"},
			HTTPS:   config.ProtocolConfig{ListenAddr: ":9501", TLS: true},
			SMPP:    config.ProtocolConfig{ListenAddr: ":2776"},
			SIGTRAN: config.ProtocolConfig{ListenAddr: ":2905"},
			XMPP:    config.ProtocolConfig{ListenAddr: ":5269"},
			OTT: map[string]config.ProtocolConfig{
				"whatsapp":  {ListenAddr: ":9600"},
				"instagram": {ListenAddr: ":9601"},
				"telegram":  {ListenAddr: ":9602"},
				"messenger": {ListenAddr: ":9603"},
				"viber":     {ListenAddr: ":9604"},
				"rcs":       {ListenAddr: ":9605"},
			},
			Voice:    config.ProtocolConfig{ListenAddr: ":9700"},
			Pipeline: config.PipelineConfig{TargetTPS: 100000, Workers: 512, QueueCapacity: 1024 * 128},
			Multi:    config.MultiTenantConfig{Enabled: true, DefaultTPSLimit: 100000, DefaultQueueDepth: 1000},
			Firewall: config.FirewallConfig{Enabled: true, ContentFilter: true, RateLimit: true, GeoIP: true, AnomalyDetect: true},
			SCE:      config.ServiceCreationConfig{Enabled: true, TemplatePath: "./templates", SandboxTTL: time.Hour},
			SDP:      config.SDPConfig{Enabled: true, WorkflowQueue: 2048, Timeout: time.Second},
			Flex:     config.FlexConfig{DeploymentModes: []string{"SaaS", "On-Prem"}, PaymentOptions: []string{"License", "MRC", "Installment"}, ServiceTiers: []string{"Core", "Enterprise", "Strategic"}},
		}
	}
	return config.MustLoad(cfgPath)
}
