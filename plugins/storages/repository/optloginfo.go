package storage

import (
	"strings"
	"sync"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type OperateStorage struct {
	db      *DBProvider
	log     *zap.Logger
	writeMu sync.Mutex // 串行化写操作，避免 SQLite 并发写锁冲突
}

func (o *OperateStorage) Create(log *model.OperateLog) error {
	o.writeMu.Lock()
	defer o.writeMu.Unlock()

	// 写锁由全局连接池(MaxOpenConns=1)串行化，此处仅做瞬时锁冲突的重试兜底
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		err = o.db.Create(log).Error
		if err == nil {
			return nil
		}
		if !isSQLiteBusy(err) {
			break
		}
	}
	o.log.Error("Failed to create operate log", zap.Error(err))
	return err
}

func (o *OperateStorage) PruneOldest(maxCount int) (int64, error) {
	if maxCount <= 0 {
		return 0, nil
	}
	o.writeMu.Lock()
	defer o.writeMu.Unlock()

	var total int64
	if err := o.db.Model(&model.OperateLog{}).Count(&total).Error; err != nil {
		return 0, err
	}
	excess := total - int64(maxCount)
	if excess <= 0 {
		return 0, nil
	}
	var cutoff model.OperateLog
	if err := o.db.Order("id ASC").Offset(int(excess - 1)).Select("id").Take(&cutoff).Error; err != nil {
		return 0, err
	}
	if cutoff.ID == 0 {
		return 0, nil
	}
	result := o.db.Where("id <= ?", cutoff.ID).Delete(&model.OperateLog{})
	if result.Error != nil {
		return 0, result.Error
	}
	o.log.Info("pruned old operation logs", zap.Int64("deleted", result.RowsAffected), zap.Int("maxCount", maxCount))
	return result.RowsAffected, nil
}

func isSQLiteBusy(err error) bool {
	return err != nil && strings.Contains(err.Error(), "database is locked")
}

func (o *OperateStorage) FindByRespTimeBetween(startTime, endTime int64, p *model.Pageable) ([]model.OperateLog, int64, error) {
	operateLogs := make([]model.OperateLog, 0)
	var total int64
	query := o.db.Model(&model.OperateLog{}).Where("resp_time >= ? AND resp_time <= ?", startTime, endTime).Count(&total)
	err := o.applyPagination(query, p).Find(&operateLogs).Error
	if err != nil {
		o.log.Error("Failed to find operate logs", zap.Error(err))
		return operateLogs, total, err
	}
	return operateLogs, total, nil
}

func (o *OperateStorage) FindAllByOperator(operator string, p *model.Pageable) ([]model.OperateLog, int64, error) {
	operateLogs := make([]model.OperateLog, 0)
	var total int64
	query := o.db.Model(&model.OperateLog{}).Where("operator = ?", operator).Count(&total)
	err := o.applyPagination(query, p).Find(&operateLogs).Error
	if err != nil {
		o.log.Error("Failed to find operate logs", zap.Error(err))
		return operateLogs, total, err
	}
	return operateLogs, total, nil
}

func (o *OperateStorage) FindByOperatorAndRespTimeBetween(operator string, startTime, endTime int64, p *model.Pageable) ([]model.OperateLog, int64, error) {
	operateLogs := make([]model.OperateLog, 0)
	var total int64
	query := o.db.Model(&model.OperateLog{}).Where("operator = ? AND resp_time >= ? AND resp_time <= ?", operator, startTime, endTime).Count(&total)
	err := o.applyPagination(query, p).Find(&operateLogs).Error
	if err != nil {
		o.log.Error("Failed to find operate logs", zap.Error(err))
		return operateLogs, total, err
	}
	return operateLogs, total, nil
}

func (o *OperateStorage) FindAll(p *model.Pageable) ([]model.OperateLog, int64, error) {
	operateLogs := make([]model.OperateLog, 0)
	var total int64
	query := o.db.Model(&model.OperateLog{}).Count(&total)
	// 执行分页查询
	err := o.applyPagination(query, p).Find(&operateLogs).Error
	if err != nil {
		o.log.Error("Failed to find operate logs", zap.Error(err))
		return operateLogs, total, err
	}

	return operateLogs, total, nil
}

func (o *OperateStorage) applyPagination(query *gorm.DB, p *model.Pageable) *gorm.DB {
	offset := p.Page * p.Size
	order := p.SortBy
	if p.SortDesc {
		order += " DESC"
	} else {
		order += " ASC"
	}
	return query.Offset(offset).Limit(p.Size).Order(order)
}
