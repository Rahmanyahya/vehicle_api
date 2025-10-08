package configs

import "github.com/spf13/viper"

type options struct {
	configFolder []string
	configFile   string
	configType   string
}

var config *Config

func Init(opts ...Options) error {
	opt := &options{
		configFolder: []string{"./configs"},
		configFile:   "config",
		configType:   "yaml",
	}

	for _, optFunc := range opts {
		optFunc(opt)
	}

	for _, configFolder := range opt.configFolder {
		viper.AddConfigPath(configFolder)
	}

	viper.SetConfigName(opt.configFile)
	viper.SetConfigType(opt.configType)
	viper.AutomaticEnv()

	config = new(Config)

	err := viper.ReadInConfig()
	if err != nil {
		return err
	}

	return viper.Unmarshal(&config)
}

type Options func(*options)

func WithConfigFolder (configFolder []string) Options {
	return func(opt *options) {
		opt.configFolder = configFolder
	}
}

func WithConfigFile (configFile string) Options {
	return func(opt *options) {
		opt.configFile = configFile
	}
}

func WithConfigType (configType string) Options {
	return func(opt *options) {
		opt.configType = configType
	}
}

func GetConfig() *Config {
	if config == nil {
		config = &Config{}
	} 

	return config
}