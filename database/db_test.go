package database

import (
	"context"
	"github.com/icinga/icinga-go-library/config"
	"github.com/icinga/icinga-go-library/logging"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
	"testing"
)

func TestNewDbFromConfig_GetAddr(t *testing.T) {
	tests := []struct {
		name string
		conf *Config
		addr string
	}{
		{
			name: "mysql-simple",
			conf: &Config{
				Type:     "mysql",
				Host:     "example.com",
				Database: "db",
				User:     "user",
			},
			addr: "mysql://user@example.com:3306/db",
		},
		{
			name: "mysql-custom-port",
			conf: &Config{
				Type:     "mysql",
				Host:     "example.com",
				Port:     1234,
				Database: "db",
				User:     "user",
			},
			addr: "mysql://user@example.com:1234/db",
		},
		{
			name: "mysql-tls",
			conf: &Config{
				Type:       "mysql",
				Host:       "example.com",
				Database:   "db",
				User:       "user",
				TlsOptions: config.TLS{TLSCommon: config.TLSCommon{Enable: true}},
			},
			addr: "mysql+tls://user@example.com:3306/db",
		},
		{
			name: "mysql-unix-domain-socket",
			conf: &Config{
				Type:     "mysql",
				Host:     "/var/empty/mysql.sock",
				Database: "db",
				User:     "user",
			},
			addr: "mysql://user@(/var/empty/mysql.sock)/db",
		},
		{
			name: "pgsql-simple",
			conf: &Config{
				Type:     "pgsql",
				Host:     "example.com",
				Database: "db",
				User:     "user",
			},
			addr: "pgsql://user@example.com:5432/db",
		},
		{
			name: "pgsql-custom-port",
			conf: &Config{
				Type:     "pgsql",
				Host:     "example.com",
				Port:     1234,
				Database: "db",
				User:     "user",
			},
			addr: "pgsql://user@example.com:1234/db",
		},
		{
			name: "pgsql-tls",
			conf: &Config{
				Type:       "pgsql",
				Host:       "example.com",
				Database:   "db",
				User:       "user",
				TlsOptions: config.TLS{TLSCommon: config.TLSCommon{Enable: true}},
			},
			addr: "pgsql+tls://user@example.com:5432/db",
		},
		{
			name: "pgsql-unix-domain-socket",
			conf: &Config{
				Type:     "pgsql",
				Host:     "/var/empty/pgsql",
				Database: "db",
				User:     "user",
			},
			addr: "pgsql://user@(/var/empty/pgsql/.s.PGSQL.5432)/db",
		},
		{
			name: "pgsql-unix-domain-socket-custom-port",
			conf: &Config{
				Type:     "pgsql",
				Host:     "/var/empty/pgsql",
				Port:     1234,
				Database: "db",
				User:     "user",
			},
			addr: "pgsql://user@(/var/empty/pgsql/.s.PGSQL.1234)/db",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db, err := NewDbFromConfig(
				test.conf,
				logging.NewLogger(zaptest.NewLogger(t).Sugar(), 0),
				RetryConnectorCallbacks{})
			require.NoError(t, err)
			require.Equal(t, test.addr, db.GetAddr())
		})
	}
}

func TestDB_StreamedEmpty(t *testing.T) {
	// The zero DB has no connection, so any statement execution would panic.
	db := &DB{}

	tests := []struct {
		name   string
		stream func(context.Context, <-chan Entity) error
	}{
		{"CreateStreamed", func(ctx context.Context, entities <-chan Entity) error {
			return db.CreateStreamed(ctx, entities)
		}},
		{"CreateIgnoreStreamed", func(ctx context.Context, entities <-chan Entity) error {
			return db.CreateIgnoreStreamed(ctx, entities)
		}},
		{"UpsertStreamed", func(ctx context.Context, entities <-chan Entity) error {
			return db.UpsertStreamed(ctx, entities)
		}},
		{"UpdateStreamed", db.UpdateStreamed},
		{"Upsert.Stream", NewUpsert(db).Stream},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entities := make(chan Entity)
			close(entities)

			require.NoError(t, tt.stream(t.Context(), entities))
		})
	}
}
