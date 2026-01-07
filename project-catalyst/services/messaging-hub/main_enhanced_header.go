package main

import (
	"context"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"strings"

	"github.com/redis/go-redis/v9"
	"github.com/catalyst/vas/services/messaging-hub/internal/channels/whatsapp"
	"github.com/catalyst/vas/services/messaging-hub/internal/providers"
	httpprov "github.com/catalyst/vas/services/messaging-hub/internal/providers/http"
	"github.com/catalyst/vas/services/messaging-hub/internal/providers/smpp"
	"github.com/catalyst/vas/services/messaging-hub/internal/models"
	"github.com/project-catalyst/pkg/config"
	"github.com/project-catalyst/pkg/database/dragonfly"
	"github.com/project-catalyst/pkg/server"
	"github.com/project-catalyst/pkg/auth"
)

// Message Type Classification
type MessageType string

const (
	MessageTypeTransactional MessageType = "transactional"
	MessageTypePromotional   MessageType = "promotional"
)

var (
	version   = "dev"
	commit    = "none"
	buildTime = "unknown"
	
	// Differential Pricing
	messagePricing = map[MessageType]float64{
		MessageTypeTransactional: 4.00, // NGN
		MessageTypePromotional:   2.00, // NGN (50% discount)
	}
)
