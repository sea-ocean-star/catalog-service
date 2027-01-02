package rcpostgres

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"github.com/uptrace/bun/migrate"

	"github.com/sea-ocean-star/catalog-service/internal/app/config/section"
	"github.com/sea-ocean-star/catalog-service/migration"
)

type (
	Client struct {
		_bunDB
		rawBunDB *bun.DB

		cfg section.RepositoryPostgres
	}

	_bunDB = bun.IDB
)

func (c *Client) GetRawBunDB() *bun.DB {
	return c.rawBunDB
}

func NewClient(ctx context.Context, cfg section.RepositoryPostgres) (*Client, error) {
	var u url.URL
	u.Scheme = "postgres"
	u.Host = cfg.Address
	u.User = url.UserPassword(cfg.Username, cfg.Password)
	u.Path = cfg.Name

	args := make(url.Values)
	args.Set("sslmode", "disable")
	args.Set("dial_timeout", "5s")
	args.Set("read_timeout", "10s")
	args.Set("write_timeout", "10s")
	u.RawQuery = args.Encode()

	dsn := u.String()

	log.Println("postgres connection settings",
		"dial_timeout", args.Get("dial_timeout"),
		"read_timeout", args.Get("read_timeout"),
		"write_timeout", args.Get("write_timeout"),
	)

	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))
	sqldb.SetMaxOpenConns(10)

	db := bun.NewDB(sqldb, pgdialect.New(), bun.WithDiscardUnknownColumns())

	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		return nil, fmt.Errorf("postgres ping %w", err)
	}

	return &Client{
		_bunDB:   db,
		rawBunDB: db,
		cfg:      cfg,
	}, nil
}

func (c *Client) Migrate(ctx context.Context) (oldVer, newVer int64, err error) {
	migrations := migrate.NewMigrations()

	if err = migrations.Discover(migration.Postgres); err != nil {
		return 0, 0, fmt.Errorf("failed to discover migrations: %w", err)
	}

	migrator := migrate.NewMigrator(c.rawBunDB, migrations,
		migrate.WithTableName(c.cfg.MigrationTable),
		migrate.WithLocksTableName(c.cfg.MigrationTable+"_lock"),
		migrate.WithMarkAppliedOnSuccess(true))

	if err = migrator.Init(ctx); err != nil {
		return 0, 0, fmt.Errorf("failed init table migrations: %w", err)
	}

	appliedOld, err := migrator.AppliedMigrations(ctx)
	if err != nil {
		return 0, 0, err
	}

	for _, mg := range appliedOld {
		v, _ := strconv.ParseInt(mg.Name, 10, 64)
		if v > oldVer {
			oldVer = v
		}
	}

	appliedNew, err := migrator.Migrate(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("failed in the migrator: %w", err)
	}

	newVer = oldVer

	for _, mg := range appliedNew.Migrations {
		v, _ := strconv.ParseInt(mg.Name, 10, 64)
		if v > newVer {
			newVer = v
		}
	}

	return oldVer, newVer, nil
}
