package config

import (
	"encoding/json"
	"os"
	"sync/atomic"
)

type ConfigManager struct {
	currentConfig atomic.Pointer[Config]
	path          string
}

func NewConfigManager(path string) (*ConfigManager, error) {
	cm := &ConfigManager{path: path}
	if err := cm.Reload(); err != nil {
		return nil, err
	}
	return cm, nil
}

func (cm *ConfigManager) Reload() error {
	fileData, err := os.ReadFile(cm.path)
	if err != nil {
		return err
	}

	var newCfg Config
	if err := json.Unmarshal(fileData, &newCfg); err != nil {
		return err
	}

	cm.currentConfig.Store(&newCfg)
	return nil
}

func (cm *ConfigManager) GetBootstraps() Bootstraps {
	return cm.currentConfig.Load().Bootstrap
}

func (cm *ConfigManager) GetPrivileges() Privileges {
	return cm.currentConfig.Load().Privilege
}

func (cm *ConfigManager) GetPemissions() Permissions {
	return cm.currentConfig.Load().Permission
}

func (cm *ConfigManager) GetTokens() Tokens {
	return cm.currentConfig.Load().Token
}

func (cm *ConfigManager) GetRoleDefault() QueryValues {
	return cm.currentConfig.Load().PaginatedDefault.Role
}
