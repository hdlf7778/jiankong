package config

type Erp struct {
	Domain string `mapstructure:"domain" json:"domain" yaml:"domain"`
}

func (e *Erp) GetErpRequestConfig() string {

	return e.Domain
}
