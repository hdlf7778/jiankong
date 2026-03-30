package config

import (
	"encoding/base64"
	"fmt"
)

type Mall struct {
	Domain     string `mapstructure:"domain" json:"domain" yaml:"domain"`
	Ak         string `mapstructure:"ak" json:"ak" yaml:"ak"`
	Sk         string `mapstructure:"sk" json:"sk" yaml:"sk"`
	OpenDomain string `mapstructure:"openDomain" json:"openDomain" yaml:"openDomain"`
	PcDomain   string `mapstructure:"pcDomain" json:"pcDomain" yaml:"pcDomain"`
}

func (m *Mall) GetMallOpenRequestConfig() (string, string, string) {
	ak := m.Ak
	sk := m.Sk
	openDomain := m.OpenDomain
	return ak, sk, openDomain
}

func (m *Mall) GetSign(ak string, sk string) string {
	str := fmt.Sprintf("%v:%v", ak, sk)
	return base64.StdEncoding.EncodeToString([]byte(str))
}

func (m *Mall) GetHeader(ak string, sk string) map[string]string {
	return map[string]string{
		"Authorization": "Basic " + m.GetSign(ak, sk),
	}
}
