package initiator

import (
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	redisclient "github.com/redis/go-redis/v9"
)

type Platform struct {
	Logger *slog.Logger
	DB     *pgxpool.Pool
	Redis  *redisclient.Client
}

func InitPlatform(cfg *Config) (*Platform, error) {
	logger := InitLogger()

	db, err := InitStorage(cfg.DatabaseURL)
	if err != nil {
		logger.Error("PostgreSQL initialization failed", "error", err)
		return nil, fmt.Errorf("initializing PostgreSQL: %w", err)
	}

	redisConn, err := InitRedis(cfg.RedisAddress)
	if err != nil {
		db.Close()
		logger.Error("Redis initialization failed", "error", err)
		return nil, fmt.Errorf("initializing Redis: %w", err)
	}

	return &Platform{
		Logger: logger,
		DB:     db,
		Redis:  redisConn,
	}, nil
}

func (p *Platform) Close() {
	if p == nil {
		return
	}

	if p.DB != nil {
		p.DB.Close()
	}

	if p.Redis != nil {
		_ = p.Redis.Close()
	}

	if p.Logger != nil {
		p.Logger.Info("Platform resources closed")
	}
}
