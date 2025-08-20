package domain

// SignatureVO represents the data for an Android resigning request.
type SignatureVO struct {
	Code          string `json:"code"`
	Platform      string `json:"platform"`
	AppURL        string `json:"appUrl"`
	VersionCode   string `json:"versionCode"`
	SignURL       string `json:"signUrl"`
	Alias         string `json:"alias"`
	PackageName   string `json:"packageName"`
	SignPassword  string `json:"signPassword"`
	SignName      string `json:"signName"`
	AliasPassword string `json:"aliasPassword"`
	FirmType      int    `json:"firmType"`
	SignFile      string `json:"signFile"`
	DesURL        string `json:"desUrl"`
	ProjectName   string `json:"projectName"`
	VersionName   string `json:"versionName"`
	Type          string `json:"type"`
	AppKey        string `json:"appKey"`
	ID            int64  `json:"id"`
	Sign          string `json:"sign"`
	IP            string `json:"ip"`
	UserName      string `json:"userName"`
	Password      string `json:"password"`
	CerID         string `json:"cerId"`
	Port          int    `json:"port"`
	PrimaryAKI    string `json:"primaryAKI"`
	PrimaryAKS    string `json:"primaryAKS"`
	PrimaryBN     string `json:"primaryBN"`
	PrimaryEP     string `json:"primaryEP"`
	PrimaryAI     string `json:"primaryAI"`
	BackUpAKI     string `json:"backUpAKI"`
	BackUpAKS     string `json:"backUpAKS"`
	BackUpBN      string `json:"backUpBN"`
	BackUpEP      string `json:"backUpEP"`
	AmazonAKI     string `json:"amazonAKI"`
	AmazonAKS     string `json:"amazonAKS"`
	AmazonBN      string `json:"amazonBN"`
	AmazonEP      string `json:"amazonEP"`
	Profile       string `json:"profile"`
	Unique        string `json:"unique"`
}

// ResignVO represents the data for an iOS resigning request.
type ResignVO struct {
	ID           int64  `json:"id"`
	AppURL       string `json:"appUrl"`
	SignFile     string `json:"signFile"`
	SignPassword string `json:"signPassword"`
	Version      string `json:"version"`
	ProjectName  string `json:"projectName"`
	DisURL       string `json:"disUrl"`
	ResourceURL  string `json:"resourceUrl"`
	PrimaryAKI   string `json:"primaryAKI"`
	PrimaryAKS   string `json:"primaryAKS"`
	PrimaryBN    string `json:"primaryBN"`
	PrimaryEP    string `json:"primaryEP"`
	PrimaryAI    string `json:"primaryAI"`
	BackUpAKI    string `json:"backUpAKI"`
	BackUpAKS    string `json:"backUpAKS"`
	BackUpBN     string `json:"backUpBN"`
	BackUpEP     string `json:"backUpEP"`
	AmazonS3AKI  string `json:"amazonS3AKI"`
	AmazonS3AKS  string `json:"amazonS3AKS"`
	AmazonS3BN   string `json:"amazonS3BN"`
	AmazonS3EP   string `json:"amazonS3EP"`
	Profile      string `json:"profile"`
	AppKey       string `json:"appKey"`
	Sign         string `json:"sign"`
	Unique       string `json:"unique"`
}

