package model

// OperateLog 操作日志结构体，用于记录系统操作日志信息
type OperateLog struct {
	ID        int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`         // 日志记录的唯一标识ID，主键且自动递增
	Opt       string `gorm:"column:opt;type:varchar(255)" json:"opt"`              // 操作类型，存储在数据库varchar(255)字段中
	Operator  string `gorm:"column:operator;type:varchar(255)" json:"operator"`    // 操作员名称，存储在数据库varchar(255)字段中
	ClientIP  string `gorm:"column:client_ip;type:varchar(255)" json:"clientIp"`   // 客户端IP地址，存储在数据库varchar(255)字段中
	ReqTime   int64  `gorm:"column:req_time;type:bigint" json:"reqTime"`           // 请求时间戳，存储在数据库bigint字段中
	RespTime  int64  `gorm:"column:resp_time;type:bigint" json:"respTime"`         // 响应时间戳，存储在数据库bigint字段中
	Result    string `gorm:"column:result;type:text" json:"result"`                // 操作结果，存储在数据库text字段中
	ReservedA string `gorm:"column:reserved_a;type:varchar(255)" json:"reservedA"` // 预留字段A，存储在数据库varchar(255)字段中
	ReservedB string `gorm:"column:reserved_b;type:varchar(255)" json:"reservedB"` // 预留字段B，存储在数据库varchar(255)字段中
	// 如果需要时间戳字段，可以添加以下
	// CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`                               // 创建时间，自动创建时间戳
	// UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"updated_at"`                               // 更新时间，自动更新时间戳
}

// TableName 设置数据库表名为 operate_log
func (OperateLog) TableName(namer Namer) string {
	return tableName(namer, "operate_log")
}

// Pageable 分页查询参数结构体
type Pageable struct {
	Page     int    // 页码，从1开始
	Size     int    // 每页大小
	SortBy   string // 排序字段
	SortDesc bool   // 是否降序排列
}

// NewPageable 创建默认的分页参数实例
// 默认页码为0，每页大小为20，按id字段降序排序
func NewPageable() *Pageable {
	return &Pageable{
		Page:     0,
		Size:     20,
		SortBy:   "id",
		SortDesc: true,
	}
}

// SetPage 设置页码
// 参数 num: 页码数
// 返回值: Pageable指针，支持链式调用
func (p *Pageable) SetPage(num int) *Pageable {
	p.Page = num
	return p
}

// SetSize 设置每页大小
// 参数 size: 每页记录数
// 返回值: Pageable指针，支持链式调用
func (p *Pageable) SetSize(size int) *Pageable {
	p.Size = size
	return p
}

// SetSortBy 设置排序字段
// 参数 sortBy: 排序字段名
// 返回值: Pageable指针，支持链式调用
func (p *Pageable) SetSortBy(sortBy string) *Pageable {
	p.SortBy = sortBy
	return p
}

// SetSortDesc 设置降序排序
// 返回值: Pageable指针，支持链式调用
func (p *Pageable) SetSortDesc() *Pageable {
	p.SortDesc = true
	return p
}

// SetSortAsc 设置升序排序
// 返回值: Pageable指针，支持链式调用
func (p *Pageable) SetSortAsc() *Pageable {
	p.SortDesc = false
	return p
}

// IOperateLogMng 操作日志管理接口，定义了对操作日志的各种查询方法
type IOperateLogMng interface {
	// Create persists one completed operation log entry.
	Create(log *OperateLog) error
	// PruneOldest keeps only the newest maxCount operation logs.
	PruneOldest(maxCount int) (int64, error)

	// FindByRespTimeBetween 根据响应时间范围查询操作日志
	// 参数 startTime: 开始时间戳
	// 参数 endTime: 结束时间戳
	// 参数 p: 分页参数
	// 返回值: 操作日志列表、总数和可能的错误
	FindByRespTimeBetween(startTime, endTime int64, p *Pageable) ([]OperateLog, int64, error)

	// FindAllByOperator 根据操作员查询所有操作日志
	// 参数 operator: 操作员名称
	// 参数 p: 分页参数
	// 返回值: 操作日志列表、总数和可能的错误
	FindAllByOperator(operator string, p *Pageable) ([]OperateLog, int64, error)

	// FindByOperatorAndRespTimeBetween 根据操作员和响应时间范围查询操作日志
	// 参数 operator: 操作员名称
	// 参数 startTime: 开始时间戳
	// 参数 endTime: 结束时间戳
	// 参数 p: 分页参数
	// 返回值: 操作日志列表、总数和可能的错误
	FindByOperatorAndRespTimeBetween(operator string, startTime, endTime int64, p *Pageable) ([]OperateLog, int64, error)

	// FindAll 查询所有操作日志
	// 参数 p: 分页参数
	// 返回值: 操作日志列表、总数和可能的错误
	FindAll(p *Pageable) ([]OperateLog, int64, error)
}
