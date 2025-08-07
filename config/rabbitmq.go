package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// RabbitMQConfig holds RabbitMQ configuration
type RabbitMQConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	VHost    string `mapstructure:"vhost"`

	// Exchange settings
	Exchange     string `mapstructure:"exchange"`
	ExchangeType string `mapstructure:"exchange_type"`
	Durable      bool   `mapstructure:"durable"`
	AutoDelete   bool   `mapstructure:"auto_delete"`
	Internal     bool   `mapstructure:"internal"`
	NoWait       bool   `mapstructure:"no_wait"`

	// Queue settings
	Queues RabbitMQQueuesConfig `mapstructure:"queues"`

	// Connection settings
	ConnectionTimeout time.Duration `mapstructure:"connection_timeout"`
	Heartbeat         time.Duration `mapstructure:"heartbeat"`
	ChannelMax        int           `mapstructure:"channel_max"`
	FrameSize         int           `mapstructure:"frame_size"`

	// Consumer settings
	Consumer RabbitMQConsumerConfig `mapstructure:"consumer"`

	// Publisher settings
	Publisher RabbitMQPublisherConfig `mapstructure:"publisher"`

	// Retry settings
	MaxRetries    int           `mapstructure:"max_retries"`
	RetryInterval time.Duration `mapstructure:"retry_interval"`

	// Prefetch settings
	PrefetchCount  int  `mapstructure:"prefetch_count"`
	PrefetchSize   int  `mapstructure:"prefetch_size"`
	PrefetchGlobal bool `mapstructure:"prefetch_global"`

	// TLS settings
	TLS RabbitMQTLSConfig `mapstructure:"tls"`

	// Dead Letter Exchange settings
	DeadLetter RabbitMQDeadLetterConfig `mapstructure:"dead_letter"`

	// Management settings
	Management RabbitMQManagementConfig `mapstructure:"management"`
}

// RabbitMQQueuesConfig holds queue configurations
type RabbitMQQueuesConfig struct {
	Email        RabbitMQQueueConfig `mapstructure:"email"`
	Notification RabbitMQQueueConfig `mapstructure:"notification"`
	User         RabbitMQQueueConfig `mapstructure:"user"`
	Order        RabbitMQQueueConfig `mapstructure:"order"`
	Payment      RabbitMQQueueConfig `mapstructure:"payment"`
	Audit        RabbitMQQueueConfig `mapstructure:"audit"`
}

// RabbitMQQueueConfig holds individual queue configuration
type RabbitMQQueueConfig struct {
	Name       string                 `mapstructure:"name"`
	Durable    bool                   `mapstructure:"durable"`
	AutoDelete bool                   `mapstructure:"auto_delete"`
	Exclusive  bool                   `mapstructure:"exclusive"`
	NoWait     bool                   `mapstructure:"no_wait"`
	Args       map[string]interface{} `mapstructure:"args"`
	RoutingKey string                 `mapstructure:"routing_key"`
	TTL        time.Duration          `mapstructure:"ttl"`
}

// RabbitMQConsumerConfig holds consumer configuration
type RabbitMQConsumerConfig struct {
	Name         string                 `mapstructure:"name"`
	AutoAck      bool                   `mapstructure:"auto_ack"`
	Exclusive    bool                   `mapstructure:"exclusive"`
	NoLocal      bool                   `mapstructure:"no_local"`
	NoWait       bool                   `mapstructure:"no_wait"`
	Workers      int                    `mapstructure:"workers"`
	RetryAttempt int                    `mapstructure:"retry_attempt"`
	RetryDelay   time.Duration          `mapstructure:"retry_delay"`
	Args         map[string]interface{} `mapstructure:"args"`
}

// RabbitMQPublisherConfig holds publisher configuration
type RabbitMQPublisherConfig struct {
	Mandatory   bool          `mapstructure:"mandatory"`
	Immediate   bool          `mapstructure:"immediate"`
	Persistent  bool          `mapstructure:"persistent"`
	ContentType string        `mapstructure:"content_type"`
	Priority    uint8         `mapstructure:"priority"`
	Expiration  time.Duration `mapstructure:"expiration"`
	MessageTTL  time.Duration `mapstructure:"message_ttl"`
	Confirm     bool          `mapstructure:"confirm"`
	ConfirmWait time.Duration `mapstructure:"confirm_wait"`
}

// RabbitMQTLSConfig holds TLS configuration
type RabbitMQTLSConfig struct {
	Enabled            bool   `mapstructure:"enabled"`
	CertFile           string `mapstructure:"cert_file"`
	KeyFile            string `mapstructure:"key_file"`
	CAFile             string `mapstructure:"ca_file"`
	ServerName         string `mapstructure:"server_name"`
	InsecureSkipVerify bool   `mapstructure:"insecure_skip_verify"`
}

// RabbitMQDeadLetterConfig holds dead letter exchange configuration
type RabbitMQDeadLetterConfig struct {
	Enabled        bool          `mapstructure:"enabled"`
	Exchange       string        `mapstructure:"exchange"`
	ExchangeType   string        `mapstructure:"exchange_type"`
	Queue          string        `mapstructure:"queue"`
	RoutingKey     string        `mapstructure:"routing_key"`
	TTL            time.Duration `mapstructure:"ttl"`
	MaxLength      int           `mapstructure:"max_length"`
	MaxLengthBytes int           `mapstructure:"max_length_bytes"`
	MessageTTL     time.Duration `mapstructure:"message_ttl"`
	MaxRetries     int           `mapstructure:"max_retries"`
}

// RabbitMQManagementConfig holds management API configuration
type RabbitMQManagementConfig struct {
	Enabled  bool          `mapstructure:"enabled"`
	Host     string        `mapstructure:"host"`
	Port     int           `mapstructure:"port"`
	Username string        `mapstructure:"username"`
	Password string        `mapstructure:"password"`
	Timeout  time.Duration `mapstructure:"timeout"`
	TLS      bool          `mapstructure:"tls"`
}

// GetConnectionString returns RabbitMQ connection string
func (r *RabbitMQConfig) GetConnectionString() string {
	if r.TLS.Enabled {
		return fmt.Sprintf("amqps://%s:%s@%s:%d/%s",
			r.Username, r.Password, r.Host, r.Port, r.VHost)
	}
	return fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
		r.Username, r.Password, r.Host, r.Port, r.VHost)
}

// GetManagementURL returns RabbitMQ management URL
func (r *RabbitMQConfig) GetManagementURL() string {
	if r.Management.TLS {
		return fmt.Sprintf("https://%s:%d", r.Management.Host, r.Management.Port)
	}
	return fmt.Sprintf("http://%s:%d", r.Management.Host, r.Management.Port)
}

// ValidateConfig validates RabbitMQ configuration
func (r *RabbitMQConfig) ValidateConfig() error {
	if r.Host == "" {
		return fmt.Errorf("rabbitmq host is required")
	}
	if r.Port <= 0 {
		return fmt.Errorf("rabbitmq port must be positive")
	}
	if r.Username == "" {
		return fmt.Errorf("rabbitmq username is required")
	}
	if r.Password == "" {
		return fmt.Errorf("rabbitmq password is required")
	}
	if r.VHost == "" {
		r.VHost = "/"
	}
	if r.Exchange == "" {
		return fmt.Errorf("rabbitmq exchange is required")
	}
	if r.ExchangeType == "" {
		r.ExchangeType = "topic"
	}
	if r.ConnectionTimeout <= 0 {
		r.ConnectionTimeout = 30 * time.Second
	}
	if r.Heartbeat <= 0 {
		r.Heartbeat = 60 * time.Second
	}
	if r.MaxRetries < 0 {
		r.MaxRetries = 3
	}
	if r.RetryInterval <= 0 {
		r.RetryInterval = 5 * time.Second
	}
	return nil
}

// LoadRabbitMQConfig loads RabbitMQ configuration from file
func LoadRabbitMQConfig() (*RabbitMQConfig, error) {
	var config RabbitMQConfig

	if err := viper.UnmarshalKey("rabbitmq", &config); err != nil {
		return nil, fmt.Errorf("unable to decode rabbitmq config: %v", err)
	}

	if err := config.ValidateConfig(); err != nil {
		return nil, fmt.Errorf("invalid rabbitmq config: %v", err)
	}

	return &config, nil
}

// SetDefaultRabbitMQConfig sets default RabbitMQ configuration values
func SetDefaultRabbitMQConfig() {
	viper.SetDefault("rabbitmq.host", "localhost")
	viper.SetDefault("rabbitmq.port", 5672)
	viper.SetDefault("rabbitmq.username", "guest")
	viper.SetDefault("rabbitmq.password", "guest")
	viper.SetDefault("rabbitmq.vhost", "/")

	viper.SetDefault("rabbitmq.exchange", "main_exchange")
	viper.SetDefault("rabbitmq.exchange_type", "topic")
	viper.SetDefault("rabbitmq.durable", true)
	viper.SetDefault("rabbitmq.auto_delete", false)
	viper.SetDefault("rabbitmq.internal", false)
	viper.SetDefault("rabbitmq.no_wait", false)

	viper.SetDefault("rabbitmq.connection_timeout", "30s")
	viper.SetDefault("rabbitmq.heartbeat", "60s")
	viper.SetDefault("rabbitmq.channel_max", 0)
	viper.SetDefault("rabbitmq.frame_size", 131072)

	viper.SetDefault("rabbitmq.consumer.auto_ack", false)
	viper.SetDefault("rabbitmq.consumer.exclusive", false)
	viper.SetDefault("rabbitmq.consumer.no_local", false)
	viper.SetDefault("rabbitmq.consumer.no_wait", false)
	viper.SetDefault("rabbitmq.consumer.workers", 1)
	viper.SetDefault("rabbitmq.consumer.retry_attempt", 3)
	viper.SetDefault("rabbitmq.consumer.retry_delay", "5s")

	viper.SetDefault("rabbitmq.publisher.mandatory", false)
	viper.SetDefault("rabbitmq.publisher.immediate", false)
	viper.SetDefault("rabbitmq.publisher.persistent", true)
	viper.SetDefault("rabbitmq.publisher.content_type", "application/json")
	viper.SetDefault("rabbitmq.publisher.priority", 0)
	viper.SetDefault("rabbitmq.publisher.confirm", true)
	viper.SetDefault("rabbitmq.publisher.confirm_wait", "5s")

	viper.SetDefault("rabbitmq.max_retries", 3)
	viper.SetDefault("rabbitmq.retry_interval", "5s")

	viper.SetDefault("rabbitmq.prefetch_count", 10)
	viper.SetDefault("rabbitmq.prefetch_size", 0)
	viper.SetDefault("rabbitmq.prefetch_global", false)

	viper.SetDefault("rabbitmq.tls.enabled", false)
	viper.SetDefault("rabbitmq.tls.insecure_skip_verify", false)

	viper.SetDefault("rabbitmq.dead_letter.enabled", false)
	viper.SetDefault("rabbitmq.dead_letter.exchange", "dlx")
	viper.SetDefault("rabbitmq.dead_letter.exchange_type", "topic")
	viper.SetDefault("rabbitmq.dead_letter.queue", "dlq")
	viper.SetDefault("rabbitmq.dead_letter.routing_key", "dead_letter")
	viper.SetDefault("rabbitmq.dead_letter.max_retries", 3)

	viper.SetDefault("rabbitmq.management.enabled", false)
	viper.SetDefault("rabbitmq.management.host", "localhost")
	viper.SetDefault("rabbitmq.management.port", 15672)
	viper.SetDefault("rabbitmq.management.timeout", "30s")
	viper.SetDefault("rabbitmq.management.tls", false)

	// Default queue configurations
	viper.SetDefault("rabbitmq.queues.email.name", "email_queue")
	viper.SetDefault("rabbitmq.queues.email.durable", true)
	viper.SetDefault("rabbitmq.queues.email.auto_delete", false)
	viper.SetDefault("rabbitmq.queues.email.exclusive", false)
	viper.SetDefault("rabbitmq.queues.email.routing_key", "email.*")

	viper.SetDefault("rabbitmq.queues.notification.name", "notification_queue")
	viper.SetDefault("rabbitmq.queues.notification.durable", true)
	viper.SetDefault("rabbitmq.queues.notification.auto_delete", false)
	viper.SetDefault("rabbitmq.queues.notification.exclusive", false)
	viper.SetDefault("rabbitmq.queues.notification.routing_key", "notification.*")

	viper.SetDefault("rabbitmq.queues.user.name", "user_queue")
	viper.SetDefault("rabbitmq.queues.user.durable", true)
	viper.SetDefault("rabbitmq.queues.user.auto_delete", false)
	viper.SetDefault("rabbitmq.queues.user.exclusive", false)
	viper.SetDefault("rabbitmq.queues.user.routing_key", "user.*")

	viper.SetDefault("rabbitmq.queues.order.name", "order_queue")
	viper.SetDefault("rabbitmq.queues.order.durable", true)
	viper.SetDefault("rabbitmq.queues.order.auto_delete", false)
	viper.SetDefault("rabbitmq.queues.order.exclusive", false)
	viper.SetDefault("rabbitmq.queues.order.routing_key", "order.*")

	viper.SetDefault("rabbitmq.queues.payment.name", "payment_queue")
	viper.SetDefault("rabbitmq.queues.payment.durable", true)
	viper.SetDefault("rabbitmq.queues.payment.auto_delete", false)
	viper.SetDefault("rabbitmq.queues.payment.exclusive", false)
	viper.SetDefault("rabbitmq.queues.payment.routing_key", "payment.*")

	viper.SetDefault("rabbitmq.queues.audit.name", "audit_queue")
	viper.SetDefault("rabbitmq.queues.audit.durable", true)
	viper.SetDefault("rabbitmq.queues.audit.auto_delete", false)
	viper.SetDefault("rabbitmq.queues.audit.exclusive", false)
	viper.SetDefault("rabbitmq.queues.audit.routing_key", "audit.*")
}
