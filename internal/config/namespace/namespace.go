package namespace

type ApolloNamespace = string

// Global为主站通用配置，其他项目可直接使用该配置
const (
	Application ApolloNamespace = "application"
	Common                      = "Common" //共用配置
	Redis                       = "Redis"
	Encryption                  = "Encryption"
	Site                        = "Site"
	SiteSlave                   = "SiteSlave"
)
