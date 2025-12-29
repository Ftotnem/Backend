// go/shared/registry/types.go (or within cluster/registrar.go, depending on preferred structure)
package registry // or cluster, if that's the package where ServiceRegistrar lives

import "time"

// ServiceInfo represents the details of a registered service instance.
// This information is stored in Redis and used for service discovery.
type ServiceInfo struct {
	ServiceID   string            `json:"serviceId"`          // Unique ID for this specific instance (e.g., a UUID)
	ServiceType string            `json:"serviceType"`        // Type of service (e.g., "game-service", "player-service")
	IP          string            `json:"ip"`                 // IP address where the service is listening
	Port        int               `json:"port"`               // Port where the service is listening
	LastSeen    time.Time         `json:"lastSeen"`           // Timestamp of the last successful heartbeat
	Metadata    map[string]string `json:"metadata,omitempty"` // Optional: additional key-value pairs (e.g., "version", "region")
	// Add any other fields relevant for discovering and connecting to a service
}

// ServiceConfig is used to configure a service instance for registration.
// This is often slightly different from ServiceInfo as it might include
// registration-specific parameters like heartbeat intervals.
type ServiceConfig struct {
	ServiceID         string
	ServiceType       string
	IP                string
	Port              int
	HeartbeatInterval time.Duration
	HeartbeatTTL      time.Duration // How long a service is considered valid without a heartbeat
	CleanupInterval   time.Duration // How often the registrar cleans up expired entries
	InitialMetadata   map[string]string
}
