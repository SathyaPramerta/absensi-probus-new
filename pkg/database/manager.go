package database

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/probus/absensi-probus-v2/pkg/config"
	applogger "github.com/probus/absensi-probus-v2/pkg/logger"
	"github.com/probus/absensi-probus-v2/pkg/utils"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// localTimestampCodec interprets PostgreSQL "timestamp without time zone" values
// as wall-clock time in the configured application timezone instead of UTC.
type localTimestampCodec struct {
	base pgtype.TimestampCodec
	loc  *time.Location
}

func (c localTimestampCodec) FormatSupported(format int16) bool {
	return c.base.FormatSupported(format)
}

func (c localTimestampCodec) PreferredFormat() int16 {
	return c.base.PreferredFormat()
}

func (c localTimestampCodec) PlanEncode(m *pgtype.Map, oid uint32, format int16, value any) pgtype.EncodePlan {
	return c.base.PlanEncode(m, oid, format, value)
}

type localTimestampScanPlan struct {
	base pgtype.ScanPlan
	loc  *time.Location
}

func (p localTimestampScanPlan) Scan(src []byte, target any) error {
	if err := p.base.Scan(src, target); err != nil {
		return err
	}
	if ts, ok := target.(*pgtype.Timestamp); ok && ts.Valid && ts.InfinityModifier == pgtype.Finite && p.loc != nil {
		ts.Time = time.Date(
			ts.Time.Year(), ts.Time.Month(), ts.Time.Day(),
			ts.Time.Hour(), ts.Time.Minute(), ts.Time.Second(), ts.Time.Nanosecond(),
			p.loc,
		)
	}
	return nil
}

func (c localTimestampCodec) PlanScan(m *pgtype.Map, oid uint32, format int16, target any) pgtype.ScanPlan {
	plan := c.base.PlanScan(m, oid, format, target)
	if plan == nil {
		return nil
	}
	return localTimestampScanPlan{base: plan, loc: c.loc}
}

func (c localTimestampCodec) DecodeDatabaseSQLValue(m *pgtype.Map, oid uint32, format int16, src []byte) (driver.Value, error) {
	val, err := c.base.DecodeDatabaseSQLValue(m, oid, format, src)
	if err != nil {
		return nil, err
	}
	if t, ok := val.(time.Time); ok && c.loc != nil {
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), c.loc), nil
	}
	return val, nil
}

func (c localTimestampCodec) DecodeValue(m *pgtype.Map, oid uint32, format int16, src []byte) (any, error) {
	val, err := c.base.DecodeValue(m, oid, format, src)
	if err != nil {
		return nil, err
	}
	if t, ok := val.(time.Time); ok && c.loc != nil {
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), c.loc), nil
	}
	return val, nil
}

type gormErrorLogger struct {
	gormlogger.Interface
}

func (l *gormErrorLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	return &gormErrorLogger{Interface: l.Interface.LogMode(level)}
}

func (l *gormErrorLogger) Error(ctx context.Context, msg string, data ...any) {
	l.Interface.Error(ctx, msg, data...)
	applogger.WriteErrorFile("[DB] "+msg, data...)
}

func (l *gormErrorLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	l.Interface.Trace(ctx, begin, fc, err)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		sql, rows := fc()
		elapsed := time.Since(begin).Round(time.Microsecond)
		applogger.WriteErrorFile("[DB] elapsed=%s rows=%d err=%v sql=%s", elapsed, rows, err, sql)
	}
}

type DBManager struct {
	mu  sync.RWMutex
	dbs map[string]*gorm.DB
}

func NewDBManager() *DBManager {
	return &DBManager{
		dbs: make(map[string]*gorm.DB),
	}
}

// Connect initializes a PostgreSQL connection and configures pooling.
func (m *DBManager) Connect(dbCfg config.DatabaseConfig, isDebug bool) (*gorm.DB, error) {
	driver := strings.ToLower(strings.TrimSpace(dbCfg.Driver))
	if driver != "" && driver != "postgres" && driver != "pgsql" {
		return nil, fmt.Errorf("unsupported database driver [%s]; only postgres is enabled", dbCfg.Driver)
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Makassar",
		dbCfg.Host, dbCfg.User, dbCfg.Password, dbCfg.DBName, dbCfg.Port, dbCfg.SSLMode,
	)

	logLevel := gormlogger.Silent
	if isDebug {
		logLevel = gormlogger.Info
	}

	baseLogger := gormlogger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		gormlogger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logLevel,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	gormCfg := &gorm.Config{
		Logger:         &gormErrorLogger{Interface: baseLogger},
		TranslateError: true,
		NowFunc:        utils.Now,
	}

	pgxCfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database DSN [%s]: %w", dbCfg.Name, err)
	}
	pgxCfg.RuntimeParams["timezone"] = "Asia/Makassar"

	sqlDB := stdlib.OpenDB(*pgxCfg, stdlib.OptionAfterConnect(func(ctx context.Context, conn *pgx.Conn) error {
		conn.TypeMap().RegisterType(&pgtype.Type{
			Name:  "timestamp",
			OID:   pgtype.TimestampOID,
			Codec: localTimestampCodec{loc: utils.Location()},
		})
		return nil
	}))

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), gormCfg)
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("failed to open database [%s]: %w", dbCfg.Name, err)
	}

	if dbCfg.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(dbCfg.MaxOpenConns)
	}
	if dbCfg.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(dbCfg.MaxIdleConns)
	}
	if dbCfg.ConnMaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(time.Duration(dbCfg.ConnMaxLifetime) * time.Minute)
	}

	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("failed to ping database [%s]: %w", dbCfg.Name, err)
	}

	m.mu.Lock()
	m.dbs[dbCfg.Name] = db
	m.mu.Unlock()

	log.Printf("[DBManager] Connected to PostgreSQL database [%s]\n", dbCfg.Name)
	return db, nil
}

func (m *DBManager) Get(name string) (*gorm.DB, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	db, exists := m.dbs[name]
	if !exists {
		return nil, fmt.Errorf("database connection [%s] not found", name)
	}
	return db, nil
}

func (m *DBManager) MustGet(name string) *gorm.DB {
	db, err := m.Get(name)
	if err != nil {
		log.Panicf("[DBManager] Fatal: %v", err)
	}
	return db
}

func (m *DBManager) Default() *gorm.DB {
	return m.MustGet("default")
}

func (m *DBManager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, db := range m.dbs {
		if sqlDB, err := db.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				applogger.Errorf("[DBManager] Error closing database [%s]: %v", name, err)
			} else {
				log.Printf("[DBManager] Closed database [%s]\n", name)
			}
		}
	}
}
