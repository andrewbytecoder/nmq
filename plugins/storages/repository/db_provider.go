package storage

import (
	"database/sql"
	"sync"

	"gorm.io/gorm"
)

// DBProvider is the stable database handle shared by every repository. Storage
// swaps its current GORM session once during delayed initialization; adding a
// repository never requires another binding entry.
type DBProvider struct {
	mu sync.RWMutex
	db *gorm.DB
}

func newDBProvider(db *gorm.DB) *DBProvider { return &DBProvider{db: db} }

func (p *DBProvider) Set(db *gorm.DB) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.db = db
}

func (p *DBProvider) Current() *gorm.DB {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.db
}

func (p *DBProvider) Find(dest any, conds ...any) *gorm.DB  { return p.Current().Find(dest, conds...) }
func (p *DBProvider) Where(query any, args ...any) *gorm.DB { return p.Current().Where(query, args...) }
func (p *DBProvider) Save(value any) *gorm.DB               { return p.Current().Save(value) }
func (p *DBProvider) Create(value any) *gorm.DB             { return p.Current().Create(value) }
func (p *DBProvider) Model(value any) *gorm.DB              { return p.Current().Model(value) }
func (p *DBProvider) Order(value any) *gorm.DB              { return p.Current().Order(value) }
func (p *DBProvider) Delete(value any, conds ...any) *gorm.DB {
	return p.Current().Delete(value, conds...)
}
func (p *DBProvider) First(dest any, conds ...any) *gorm.DB { return p.Current().First(dest, conds...) }
func (p *DBProvider) Select(query any, args ...any) *gorm.DB {
	return p.Current().Select(query, args...)
}
func (p *DBProvider) Distinct(args ...any) *gorm.DB { return p.Current().Distinct(args...) }
func (p *DBProvider) Table(name string, args ...any) *gorm.DB {
	return p.Current().Table(name, args...)
}
func (p *DBProvider) Raw(query string, values ...any) *gorm.DB {
	return p.Current().Raw(query, values...)
}
func (p *DBProvider) Exec(query string, values ...any) *gorm.DB {
	return p.Current().Exec(query, values...)
}
func (p *DBProvider) Session(session *gorm.Session) *gorm.DB { return p.Current().Session(session) }
func (p *DBProvider) Migrator() gorm.Migrator                { return p.Current().Migrator() }
func (p *DBProvider) AutoMigrate(values ...any) error        { return p.Current().AutoMigrate(values...) }
func (p *DBProvider) DB() (*sql.DB, error)                   { return p.Current().DB() }
func (p *DBProvider) Transaction(work func(*gorm.DB) error, opts ...*sql.TxOptions) error {
	return p.Current().Transaction(work, opts...)
}
