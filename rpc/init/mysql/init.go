package mysql

import "time"

type Users struct {
	UserId    uint64    `gorm:"column:user_id;type:bigint UNSIGNED;comment:用户id;primaryKey;not null;" json:"user_id"`                           // 用户id
	Username  string    `gorm:"column:username;type:varchar(50);comment:用户名;not null;" json:"username"`                                        // 用户名
	Password  string    `gorm:"column:password;type:varchar(255);comment:密码;not null;" json:"password"`                                         // 密码
	Email     string    `gorm:"column:email;type:varchar(100);comment:邮箱;not null;" json:"email"`                                               // 邮箱
	Phone     string    `gorm:"column:phone;type:varchar(20);comment:手机号;not null;" json:"phone"`                                              // 手机号
	AvatarUrl string    `gorm:"column:avatar_url;type:varchar(255);comment:头像URL;not null;" json:"avatar_url"`                                  // 头像URL
	CreatedAt time.Time `gorm:"column:created_at;type:datetime(3);comment:创建时间;not null;default:CURRENT_TIMESTAMP(3);" json:"created_at"`     // 创建时间
	LastLogin time.Time `gorm:"column:last_login;type:datetime(3);comment:最后登录时间;not null;default:CURRENT_TIMESTAMP(3);" json:"last_login"` // 最后登录时间
	IsActive  string    `gorm:"column:is_active;type:varchar(50);comment:是否激活;not null;" json:"is_active"`                                    // 是否激活
}
type Goods struct {
	GoodId              uint64    `gorm:"column:good_id;type:bigint UNSIGNED;comment:商品id;primaryKey;not null;" json:"good_id"`                     // 商品id
	GoodName            string    `gorm:"column:good_name;type:varchar(30);comment:名称;not null;" json:"good_name"`                                  // 名称
	Description         string    `gorm:"column:description;type:varchar(30);comment:描述;not null;" json:"description"`                              // 描述
	BrandId             int32     `gorm:"column:brand_id;type:int;comment:品牌id;not null;" json:"brand_id"`                                          // 品牌id
	CategoryId          int32     `gorm:"column:category_id;type:int;comment:分类id;not null;" json:"category_id"`                                    // 分类id
	Price               float64   `gorm:"column:price;type:decimal(10, 2);comment:价格;not null;" json:"price"`                                       // 价格
	Stock               int32     `gorm:"column:stock;type:int;comment:库存;not null;" json:"stock"`                                                  // 库存
	SalesCount          int32     `gorm:"column:sales_count;type:int;comment:销量;not null;" json:"sales_count"`                                      // 销量
	BatteryHealth       string    `gorm:"column:battery_health;type:varchar(100);comment:电池健康度;not null;" json:"battery_health"`                 // 电池健康度
	AppearanceGrade     string    `gorm:"column:appearance_grade;type:varchar(100);comment:外观等级;not null;" json:"appearance_grade"`               // 外观等级
	FunctionalGrade     string    `gorm:"column:functional_grade;type:varchar(100);comment:功能等级;not null;" json:"functional_grade"`               // 功能等级
	ConditionId         int64     `gorm:"column:condition_id;type:bigint;comment:商品状态id;not null;" json:"condition_id"`                           // 商品状态id
	IsOfficialCertified string    `gorm:"column:is_official_certified;type:varchar(100);comment:能否官方认证;not null;" json:"is_official_certified"` // 能否官方认证
	DeliveryTag         string    `gorm:"column:delivery_tag;type:varchar(50);comment:配送标签;not null;" json:"delivery_tag"`                        // 配送标签
	CreatedAt           time.Time `gorm:"column:created_at;type:datetime(3);comment:创建时间;not null;" json:"created_at"`                            // 创建时间
	UpdatedAt           time.Time `gorm:"column:updated_at;type:datetime(3);comment:修改时间;not null;" json:"updated_at"`                            // 修改时间
}

func (g *Goods) Create() error {
	err := DB.Create(&g).Error
	return err
}

func (g *Goods) List() (list []*Goods, err error) {
	err = DB.Find(&list).Error
	if err != nil {
		return nil, err
	}
	return
}

func (g *Goods) Show(good_name string) (list []*Goods, err error) {
	err = DB.Where("good_name like ?", good_name).Find(&list).Error
	if err != nil {
		return nil, err
	}
	return
}

func (u *Users) Created() error {
	err := DB.Create(&u).Error
	return err
}

func (u *Users) Find(phone string) error {
	err := DB.Where("phone=?", phone).Find(&u).Error
	return err
}
