package config

type AppConfig struct {
	Name        string         `json:"name"`
	ServiceName string         `json:"serviceName"`
	Env         string         `json:"env"`
	Host        string         `json:"host"`
	Port        int            `json:"port"`
	OwnerInfo   OwnerInfo      `json:"ownerInfo"`
	Database    Database       `json:"database"`
	RedisConfig RedisConfig    `json:"redisConfig"`
	Statsd      Statsd         `json:"statsd"`
	Trace       Trace          `json:"trace"`
	Logger      Logger         `json:"logger"`
	Kafka       KafkaConfig    `json:"kafka"`
	Temporal    TemporalConfig `json:"temporal"`
}

type OwnerInfo struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	URL   string `json:"url"`
}

type Database struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Name     string `json:"name"`
	Pool     struct {
		Idle     int `json:"idle"`
		Max      int `json:"max"`
		Lifetime int `json:"lifetime"`
	} `json:"pool"`
}

type CircuitBreaker struct {
	TimeoutInMs            int `json:"timeoutInMs"`
	MaxConcurrentReq       int `json:"maxConcurrentReq"`
	VolumePercentThreshold int `json:"volumePercentThreshold"`
}

type RedisConfig struct {
	Addr               string `json:"addr"`
	IdleTimeoutInSec   int    `json:"idleTimeoutInSec"`
	PoolSize           int    `json:"poolSize"`
	ReadOnlyFromSlaves bool   `json:"readOnlyFromSlaves"`
	ReadTimeoutInSec   int    `json:"readTimeoutInSec"`
	WriteTimeoutInSec  int    `json:"writeTimeoutInSec"`
	TLSEnabled         bool   `json:"tlsEnabled"`
}

type Statsd struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

type Trace struct {
	Host    string `json:"host"`
	Port    int    `json:"port"`
	Disable bool   `json:"disable"`
}

type Logger struct {
	WorkerCount     int    `json:"workerCount"`
	BufferSize      int    `json:"bufferSize"`
	LogLevel        int    `json:"logLevel"`
	StacktraceLevel int    `json:"stacktraceLevel"`
	LogFormat       string `json:"logFormat"`
}

type KafkaConfig struct {
	BootstrapServers string `json:"bootstrap.servers"`
	GroupID          string `json:"group.id"`
	AutoOffsetReset  string `json:"auto.offset.reset"`
	ProducerEnabled  bool   `json:"producer.enabled"`
}

type TemporalConfig struct {
	HostPort         string `json:"hostPort"`
	Namespace        string `json:"namespace"`
	TaskQueue        string `json:"taskQueue"`
	DraftExpiryHours int    `json:"draftExpiryHours"`
	ExpireDraftCron  string `json:"expireDraftCron"`
	Enabled          bool   `json:"enabled"`
}
