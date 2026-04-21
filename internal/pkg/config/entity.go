package config

type (
	AppConfig struct {
		Name string
	}

	HttpAppConfig struct {
		Host       string
		Port       int
		Debug      bool
		EnableDocs bool `mapstructure:"enable_docs"`
		EnableWeb  bool `mapstructure:"enable_web"`
	}

	DatabaseConfig struct {
		Driver             string
		DSN                string
		Replicas           []string
		MaxIdleConnections int `mapstructure:"max_idle_connections"`
		MaxOpenConnections int `mapstructure:"max_open_connections"`
		Host               string
		Username           string
		Password           string
		DatabaseName       string `mapstructure:"database_name"`
		Port               int64
	}

	StorageConfig struct {
		Endpoint        string `mapstructure:"endpoint"`
		AccessKey       string `mapstructure:"access_key"`
		SecretAccessKey string `mapstructure:"secret_access_key"`
		UseSSL          bool   `mapstructure:"use_ssl"`
		Bucket          string `mapstructure:"bucket"`
		Region          string `mapstructure:"region"`
	}

	WorkerAppConfig struct {
		Provider string           `mapstructure:"provider"`
		NATS     NATSWorkerConfig `mapstructure:"nats"`
	}

	NATSWorkerConfig struct {
		URL string `mapstructure:"url"`
	}

	LogConfig struct {
		File struct {
			Enable   bool   `mapstructure:"enable"`
			StdOut   string `mapstructure:"stdout"`
			Rotation bool   `mapstructure:"rotation"`
		}
	}

	EncryptionConfig struct {
		DatabaseIVKey string `mapstructure:"database_iv_key"`
	}

	RedisConfig struct {
		Connection string `mapstructure:"connection"`
		Timeout    int    `mapstructure:"timeout"`
		MaxIdle    int    `mapstructure:"max_idle"`
		MaxActive  int    `mapstructure:"max_active"`
		Prefix     string `mapstructure:"prefix"`
	}

	JWTConfig struct {
		SecretKey           string `mapstrcuture:"secret_key"`
		RefreshSecretKey    string `mapstructure:"refresh_secret_key"`
		ExpirationInSeconds int64  `mapstructure:"expiration_in_seconds"`
	}

	LLMConfig struct {
		Provider string       `mapstructure:"provider"`
		Ollama   OllamaConfig `mapstructure:"ollama"`
	}

	EmbeddingConfig struct {
		Provider string       `mapstructure:"provider"`
		Ollama   OllamaConfig `mapstructure:"ollama"`
	}

	OllamaConfig struct {
		BaseURL     string  `mapstructure:"base_url"`
		Model       string  `mapstructure:"model"`
		Temperature float32 `mapstructure:"temperature"`
		MaxTokens   int     `mapstructure:"max_tokens"`
	}

	ChunkerConfig struct {
		MaxTokens int `mapstructure:"max_tokens"`
		Overlap   int `mapstructure:"overlap"`
	}

	Config struct {
		App        AppConfig        `mapstructure:"app"`
		Database   DatabaseConfig   `mapstructure:"database"`
		Log        LogConfig        `mapstructure:"log"`
		Redis      RedisConfig      `mapstructure:"redis"`
		Storage    StorageConfig    `mapstructure:"storage"`
		JWT        JWTConfig        `mapstructure:"jwt"`
		Encryption EncryptionConfig `mapstructure:"encryption"`
		Embedding  EmbeddingConfig  `mapstructure:"embedding"`
		Chunker    ChunkerConfig    `mapstructure:"chunker"`
		LLM        LLMConfig        `mapstructure:"llm"`
		HttpApp    HttpAppConfig    `mapstructure:"http_app"`
		WorkerApp  WorkerAppConfig  `mapstructure:"worker_app"`
	}
)
