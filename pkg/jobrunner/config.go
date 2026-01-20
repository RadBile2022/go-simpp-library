package jobrunner

import (
	"time"

	"github.com/spf13/viper"
)

type JobConfig struct {
	MaxRetries int           `mapstructure:"max_retries"`
	BaseDelay  time.Duration `mapstructure:"base_delay"`
	MaxDelay   time.Duration `mapstructure:"max_delay"`
	Timeout    time.Duration `mapstructure:"timeout"`
}

func LoadJobConfig() JobConfig {
	config := JobConfig{
		MaxRetries: viper.GetInt("JOB_MAX_RETRIES"),
		BaseDelay:  viper.GetDuration("JOB_BASE_DELAY"),
		MaxDelay:   viper.GetDuration("JOB_MAX_DELAY"),
		Timeout:    viper.GetDuration("JOB_TIMEOUT"),
	}

	setDefaults(&config)
	return config
}

func setDefaults(config *JobConfig) {
	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}
	if config.BaseDelay == 0 {
		config.BaseDelay = 1 * time.Second
	}
	if config.MaxDelay == 0 {
		config.MaxDelay = 30 * time.Second
	}
	if config.Timeout == 0 {
		config.Timeout = 5 * time.Minute
	}
}
