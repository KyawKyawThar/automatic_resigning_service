package apollo

import (
	"buildSignature/internal/config"
	"buildSignature/internal/config/namespace"
	"buildSignature/internal/pkg/crossplat"
	"buildSignature/internal/pkg/utils"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/shima-park/agollo"
)

var (
	conf      config.Config
	loadMap   = make(map[namespace.ApolloNamespace]interface{}) //从apollo或者文件读取到的其他配置
	ago       agollo.Agollo
	reloadMap = sync.Map{}
)

func LoadAllNameSpace() error {
	convertLoadMap()
	//apollo成功后，初始化其他配置
	if err := initApollo(); err != nil {
		return err
	}
	//初始化应用服务器
	for k := range loadMap {
		if err := loadNamespace(k, loadMap[k]); err != nil {
			return err
		}
	}
	return nil
}

func loadNamespace(namespace namespace.ApolloNamespace, v interface{}) error {
	apoConf := config.GetFileConfig()
	fullNamespace := namespace
	if apoConf.Apollo.Prefix != "" {
		fullNamespace = fmt.Sprintf("%s.%s", apoConf.Apollo.Prefix, namespace)
	}

	b, err := utils.Cjson.Marshal(ago.GetNameSpace(fullNamespace))
	if err != nil {
		return err
	}
	fmt.Println("APOLLO LoadNamespace namespace:", fullNamespace, string(b))
	if string(b) == "{}" {
		return errors.New("read data from apollo failed, data is empty, please check and restart")
	}
	return utils.Cjson.Unmarshal(b, v)
}

func convertLoadMap() {
	loadMap = map[namespace.ApolloNamespace]interface{}{
		namespace.Application: &conf.App,
		namespace.Redis:       &conf.RedisCore,
		namespace.Encryption:  &conf.Enc,
		namespace.Common:      &conf.Common,
	}
}

func onchangeEvent() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("apollo OnchangeEnvent, recover:", r)
		}
	}()
	errorCh := ago.Start() // Start后会启动goroutine监听变化，并更新agollo对象内的配置cache
	watchCh := ago.Watch()
	for {
		select {
		case err := <-errorCh:
			// handle error
			fmt.Println("apollo start error:", err)
		case _ = <-watchCh:
			fmt.Println("receive apollo config changed notify, time=", time.Now().Format(utils.DateTimeFormat))
			reloadMap.Store("reload", time.Now().Unix())
		}
	}
}

func ReloadSelfServiceOnApolloChanged() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("ReloadSelfService, recover:", r)
		}
	}()
	go onchangeEvent()
	timer := time.NewTicker(10 * time.Second)
	for {
		timer.Reset(10 * time.Second)
		select {
		case _ = <-timer.C:
			//10秒检测是否有配置变更 如有则重启
			var lastReloadUnixTime int64
			if s, ok := reloadMap.Load("reload"); !ok {
				break
			} else {
				if lastReloadUnixTime, ok = s.(int64); !ok || lastReloadUnixTime == 0 {
					break
				}
			}
			if time.Now().Unix()-lastReloadUnixTime > 10 {
				reloadMap.Delete("reload")
				fmt.Println("receive apollo config changed, ready 2 restart, time=", time.Now().Format(utils.DateTimeFormat))
				if err := crossplat.NotifyGracefulReload(); err != nil {
					fmt.Println("restart self err:", err)
				}
			}

		}
	}
}

func initApollo() error {
	apoConf := config.GetFileConfig()

	var (
		opts []agollo.Option
		err  error
	)
	if apoConf.Apollo.Secret != "" {
		opts = append(opts, agollo.AccessKey(apoConf.Apollo.Secret))
	}

	if apoConf.Cluster != "" {
		opts = append(opts, agollo.Cluster(apoConf.Cluster))
	}

	if apoConf.Apollo.Backup != "" {
		opts = append(opts, agollo.BackupFile(apoConf.Backup))
	}

	// 自动获取所有namespace的值
	opts = append(opts,
		agollo.AutoFetchOnCacheMiss(),
		agollo.LongPollerInterval(time.Second*5),
		agollo.WithLogger(&apolloLogger{}),
		agollo.FailTolerantOnBackupExists(),
	)
	ago, err = agollo.New(apoConf.Address, apoConf.AppID, opts...)
	return err
}
