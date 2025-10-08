package configs

type (

	Config struct {
		Service Service `mapstructure:"service"`
		Database Database `mapstructure:"database"`
		Enviroment Enviroment `mapstructure:"enviroment"`
	}

	Service struct {
		Port string `mapstucture:"port"`
	}

	Database struct {
		Database string `mapstructure:"urlDatabase"`
	}

	Enviroment struct {
		Mode string `mapstructure:"mode"`
	}
)