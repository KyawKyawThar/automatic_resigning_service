package mysql

import (
	"buildSignature/internal/config"
	"buildSignature/internal/config/namespace"
	glog "buildSignature/internal/logger"
	"buildSignature/internal/pkg/utils"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var sqlDB *SqlDB

type SqlDB struct {
	Site      *gorm.DB
	SiteSlave *gorm.DB

	closeFunction []func()
}

func Site() *gorm.DB {
	return sqlDB.Site
}
func SiteSlave() *gorm.DB {
	return sqlDB.SiteSlave
}

// InitMysql init mysql
func InitMysql() (err error) {
	sqlDB = new(SqlDB)

	sqlDB.Site, err = initSqlDB(config.GetConfig().Site, false, false, namespace.Site)
	if err != nil {
		glog.Errorf("init Site db is err: %v", err)
		return err
	}

	sqlDB.SiteSlave, err = initSqlDB(config.GetConfig().SiteSlave, false, true, namespace.SiteSlave)
	if err != nil {
		glog.Errorf("init SiteSlave db is err: %v", err)
		return err
	}

	printDataBaseStatistics()
	return nil
}

// printDataBaseStatistics 打印数据库连接统计信息
func printDataBaseStatistics() {
	if config.GetConfig().App.StatDbPool {
		shardingDB := getSqlDbMap()
		go func() {
			timer := time.NewTicker(time.Minute * 2)
			for {
				select {
				case <-timer.C:
					{
						for databaseKey, db := range shardingDB {
							sqlDb, err := db.DB()
							if err != nil {
								glog.Infof("%s库获取sqlDb异常：%+v", databaseKey, err)
								continue
							}
							glog.Infof("%s库的连接池使用情况：%+v", databaseKey, sqlDb.Stats())
						}
					}
				}
			}
		}()
	}
}

func getSqlDbMap() map[namespace.ApolloNamespace]*gorm.DB {
	shardingDB := make(map[namespace.ApolloNamespace]*gorm.DB)
	if sqlDB.Site != nil {
		shardingDB[namespace.Site] = sqlDB.Site
	}
	if sqlDB.SiteSlave != nil {
		shardingDB[namespace.SiteSlave] = sqlDB.SiteSlave
	}

	return shardingDB
}

// 初始化数据库
func initSqlDB(c config.MysqlConf, isTidb, isSlave bool, databaseNameKey string) (*gorm.DB, error) {
	var logLevel logger.LogLevel
	if c.LogEnable {
		logLevel = logger.Info
	} else {
		logLevel = logger.Silent
	}
	slowSqlTime := time.Duration(config.GetConfig().App.SlowSqlTime)
	if slowSqlTime <= 0 {
		slowSqlTime = 1000 //默认毫秒
	}
	address := utils.GetRealString(config.GetConfig().Common.DBSecretKey, c.Address)
	db, err := gorm.Open(
		mysql.New(
			mysql.Config{
				DSN: address,
			},
		), &gorm.Config{
			SkipDefaultTransaction: true,
			Logger:                 logger.Default.LogMode(logLevel),
			NamingStrategy: schema.NamingStrategy{
				SingularTable: true,
			},
		},
	)
	if err != nil {
		glog.Errorf("addr=%s |err=%v", address, err)
		return nil, err
	}

	dbp, err := db.DB()
	if err != nil {
		glog.Errorf("addr=%s |err=%v", address, err)
		return nil, err
	}
	dbp.SetMaxOpenConns(c.MaxConnect)
	dbp.SetMaxIdleConns(c.IdleConnect)
	dbp.SetConnMaxLifetime(time.Duration(c.MaxLifeTime) * time.Second)

	if err = dbp.Ping(); err != nil {
		glog.Errorf("addr=%s |err=%v", address, err)
		return nil, err
	}

	sqlDB.closeFunction = append(
		sqlDB.closeFunction, func() {
			dbp.Close()
		},
	)

	return db, nil
}
func getDatabaseName(address string) string {
	defer func() {
		if p := recover(); p != nil {
			stackBytes := make([]byte, 1024)
			stackBytes = stackBytes[:runtime.Stack(stackBytes, false)]
			glog.Errorf("getDatabaseName recover:%v stack:%s", p, strings.ReplaceAll(string(stackBytes), "\n", ""))
		}
	}()
	databaseNae := ""
	databaseNameSplitStart := strings.Index(address, "/") + 1
	databaseNameSplitEnd := strings.Index(address, "?")
	if utf8.RuneCountInString(address) > databaseNameSplitStart &&
		utf8.RuneCountInString(address) >= databaseNameSplitEnd &&
		databaseNameSplitStart >= 0 {
		databaseNae = address[databaseNameSplitStart:databaseNameSplitEnd]
	}
	return databaseNae
}
func Close() {
	for i := range sqlDB.closeFunction {
		sqlDB.closeFunction[i]()
	}
}
