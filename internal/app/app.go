package app

import (
	"context"
	"log"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/vas/smsc/internal/config"
	fw "github.com/vas/smsc/internal/firewall"
	"github.com/vas/smsc/internal/messaging"
	"github.com/vas/smsc/internal/protocols/httpapi"
	"github.com/vas/smsc/internal/protocols/sigtran"
	"github.com/vas/smsc/internal/protocols/smpp"
	"github.com/vas/smsc/internal/protocols/ussd"
	"github.com/vas/smsc/internal/routing"
	"github.com/vas/smsc/internal/sce"
	"github.com/vas/smsc/internal/sdp"
	"github.com/vas/smsc/internal/storage"
	"github.com/vas/smsc/internal/tenant"
)

// Application wires the SMSC subsystems together.
type Application struct {
	cfg          *config.Config
	repo         storage.Repository
	tenants      *tenant.Manager
	broker       *messaging.Broker
	dispatcher   *messaging.Dispatcher
	firewall     *fw.Engine
	flowEngine   *sce.Engine
	orchestrator *sdp.Orchestrator
	wg           sync.WaitGroup
}

// New creates a configured Application.
func New(cfg *config.Config, repo storage.Repository) *Application {
	broker := messaging.NewBroker(cfg.Queue.Size)
	dispatcher := messaging.NewDispatcher(broker)
	dispatcher.Use(messaging.LoggingMiddleware())
	dispatcher.Use(messaging.LatencyInjector(time.Microsecond * 500))
	firewallEngine := fw.NewEngine(cfg.Firewall.CacheWindow)
	flowEngine := sce.NewEngine()
	tenants := tenant.NewManager()

	var orchestrator *sdp.Orchestrator
	if cfg.EnableSDP {
		orchestrator = sdp.NewOrchestrator(repo)
		orchestrator.RegisterConnector(&sdp.HTTPConnector{Client: noopHTTPClient{}, URL: "http://localhost:9000/sdp"})
	}

	handler := routing.NewDeliveryHandler(repo, orchestrator, firewallEngine)
	dispatcher.Register(handler)

	return &Application{
		cfg:          cfg,
		repo:         repo,
		tenants:      tenants,
		broker:       broker,
		dispatcher:   dispatcher,
		firewall:     firewallEngine,
		flowEngine:   flowEngine,
		orchestrator: orchestrator,
	}
}

// Start launches all configured subsystems.
func (a *Application) Start(ctx context.Context) error {
	for _, t := range a.cfg.Tenants {
		tenantModel := tenant.Tenant{
			ID:               t.ID,
			Name:             t.Name,
			MaxTPS:           t.MaxTPS,
			AllowedProtocols: t.AllowedProtocols,
			WebhookURL:       t.WebhookURL,
		}
		a.tenants.Upsert(ctx, tenantModel)
		if err := a.repo.StoreTenant(ctx, tenantModel); err != nil {
			log.Printf("error seeding tenant %s: %v", t.ID, err)
		}
	}

	fwRules := []fw.Rule{}
	if a.cfg.Firewall.Enabled {
		fwRules = append(fwRules, fw.Rule{ID: "default", Description: "allow all", Priority: 100, Action: fw.ActionAllow})
	}
	a.firewall.Configure(fwRules, nil)

	a.dispatcher.Start(ctx, a.cfg.Queue.DispatcherConcurrency)

	if httpCfg, ok := a.cfg.Protocols["http"]; ok {
		addr := net.JoinHostPort(httpCfg.BindAddress, strconv.Itoa(httpCfg.Port))
		srv := httpapi.New(addr, a.broker, a.repo, a.tenants, a.firewall)
		a.wg.Add(1)
		go func() {
			defer a.wg.Done()
			if err := srv.Start(ctx); err != nil {
				log.Printf("http api error: %v", err)
			}
		}()
	}

	if smppCfg, ok := a.cfg.Protocols["smpp"]; ok {
		addr := net.JoinHostPort(smppCfg.BindAddress, strconv.Itoa(smppCfg.Port))
		smppServer := smpp.New(addr, a.broker, a.firewall, a.repo)
		a.wg.Add(1)
		go func() {
			defer a.wg.Done()
			if err := smppServer.Start(ctx); err != nil {
				log.Printf("smpp server error: %v", err)
			}
		}()
	}

	if sigtranCfg, ok := a.cfg.Protocols["sigtran"]; ok {
		addr := net.JoinHostPort(sigtranCfg.BindAddress, strconv.Itoa(sigtranCfg.Port))
		sigtranServer := sigtran.New(addr, a.broker, a.firewall, a.repo)
		a.wg.Add(1)
		go func() {
			defer a.wg.Done()
			if err := sigtranServer.Start(ctx); err != nil {
				log.Printf("sigtran server error: %v", err)
			}
		}()
	}

	if a.cfg.EnableUSSDGateway {
		if ussdCfg, ok := a.cfg.Protocols["ussd"]; ok {
			addr := net.JoinHostPort(ussdCfg.BindAddress, strconv.Itoa(ussdCfg.Port))
			ussdServer := ussd.New(addr, a.flowEngine, a.broker, a.repo)
			a.wg.Add(1)
			go func() {
				defer a.wg.Done()
				if err := ussdServer.Start(ctx); err != nil {
					log.Printf("ussd server error: %v", err)
				}
			}()
		}
	}

	return nil
}

// Wait waits for background workers.
func (a *Application) Wait() {
	a.wg.Wait()
	a.dispatcher.Wait()
}

// noopHTTPClient fakes SDP HTTP connector behaviour for demonstrations.
type noopHTTPClient struct{}

// Do implements the sdp.HTTPClient interface.
func (n noopHTTPClient) Do(req *sdp.HTTPRequest) (*sdp.HTTPResponse, error) {
	log.Printf("[sdp] noop connector invoked %s %s", req.Method, req.URL)
	return &sdp.HTTPResponse{StatusCode: 202, Body: []byte("accepted")}, nil
}
