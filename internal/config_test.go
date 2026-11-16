package internal_test

import (
	"booty/internal"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfig(t *testing.T) {
	source := `
      server:
        ip: 127.0.0.1
        port: 6969

      message:
        max_size: 4096
        max_len: 2000

      database:
        health_check_attempts: 3
        interval: 30
        interval_each_attempt: 300
    `

	cfg, err := internal.LoadConfig([]byte(source))
	assert.Nil(t, err, "failed to parse yaml file")

	assert.Equal(t, "127.0.0.1", cfg.Server.Ip, "ip different")
	assert.Equal(t, "6969", cfg.Server.Port, "port different")

	assert.Equal(t, int64(4096), cfg.Message.MaxSize, "max size different")
	assert.Equal(t, int64(2000), cfg.Message.MaxLen, "max len different")

	assert.Equal(t, 3, cfg.Database.HealthCheckAttempts, "health check attempts different")
	assert.Equal(t, 30, cfg.Database.Interval, "interval different")
	assert.Equal(t, 300, cfg.Database.IntervalEachAttempt, "interval each attempt different")
}
