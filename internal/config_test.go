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

      auth:
        min_user_len: 4
        max_user_len: 69
        min_pass_len: 10
        max_pass_len: 67

      cookie:
        user_id_key: userID
        user_name_key: username
        age: 86400
        domain: localhost
        secure: false

      message:
        max_size: 4096
        max_len: 2000

      database:
        health_check_attempts: 3
        interval: 30
        interval_each_attempt: 300

      group:
        min_len: 4
        max_len: 16
    `

	cfg, err := internal.LoadConfig([]byte(source))
	assert.Nil(t, err, "failed to parse yaml file")

	assert.Equal(t, "127.0.0.1", cfg.Server.Ip, "ip different")
	assert.Equal(t, "6969", cfg.Server.Port, "port different")

	assert.Equal(t, 4, cfg.Auth.MinUserLen, "min_user_len different")
	assert.Equal(t, 69, cfg.Auth.MaxUserLen, "max_user_len different")
	assert.Equal(t, 10, cfg.Auth.MinPassLen, "min_pass_len different")
	assert.Equal(t, 67, cfg.Auth.MaxPassLen, "max_pass_len different")

	assert.Equal(t, "userID", cfg.Cookie.UserIdKey, "cookie user_id_key different")
	assert.Equal(t, "username", cfg.Cookie.UserNameKey, "cookie user_name_key different")
	assert.Equal(t, 86400, cfg.Cookie.Age, "cookie age different")
	assert.Equal(t, "localhost", cfg.Cookie.Domain, "cookie domain different")
	assert.Equal(t, false, cfg.Cookie.Secure, "cookie secure different")

	assert.Equal(t, int64(4096), cfg.Message.MaxSize, "message max_size different")
	assert.Equal(t, int64(2000), cfg.Message.MaxLen, "message max_len different")

	assert.Equal(t, 3, cfg.Database.HealthCheckAttempts, "health_check_attempts different")
	assert.Equal(t, 30, cfg.Database.Interval, "interval different")
	assert.Equal(t, 300, cfg.Database.IntervalEachAttempt, "interval_each_attempt different")

	assert.Equal(t, 4, cfg.Group.MinLen, "group max_size different")
	assert.Equal(t, 16, cfg.Group.MaxLen, "group max_len different")
}
