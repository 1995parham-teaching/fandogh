package config

import (
	"log"
	"strings"

	"github.com/1995parham-teaching/fandogh/internal/db"
	"github.com/1995parham-teaching/fandogh/internal/fs"
	"github.com/1995parham-teaching/fandogh/internal/http/jwt"
	"github.com/1995parham-teaching/fandogh/internal/logger"
	"github.com/1995parham-teaching/fandogh/internal/metric"
	telemetry "github.com/1995parham-teaching/fandogh/internal/telemetry/config"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/structs"
	"go.uber.org/fx"
)

const (
	// Prefix indicates environment variables prefix.
	// A double underscore separates the levels: FANDOGH_JWT__ACCESS_SECRET is jwt.access_secret.
	Prefix = "FANDOGH_"
)

type Config struct {
	fx.Out

	Database    db.Config        `koanf:"database"`
	FileStorage fs.Config        `koanf:"file_storage"`
	Monitoring  metric.Config    `koanf:"monitoring"`
	Logger      logger.Config    `koanf:"logger"`
	Telemetry   telemetry.Config `koanf:"telemetry"`
	JWT         jwt.Config       `koanf:"jwt"`
}

// Provide reads configuration with koanf.
func Provide() Config {
	var instance Config

	k := koanf.New(".")

	// load default configuration from file
	err := k.Load(structs.Provider(Default(), "koanf"), nil)
	if err != nil {
		log.Fatalf("error loading default: %s", err)
	}

	// load configuration from our custom config example in here
	err = k.Load(file.Provider("configs/config.example.yml"), yaml.Parser())
	if err != nil {
		log.Printf("error loading config.yml: %s", err)
	}

	// load environment variables
	// nolint: exhaustruct_v5
	err = k.Load(env.Provider(".", env.Opt{
		Prefix: Prefix,
		TransformFunc: func(k, v string) (string, any) {
			return strings.ReplaceAll(strings.ToLower(
				strings.TrimPrefix(k, Prefix)), "__", "."), v
		},
	}), nil)
	if err != nil {
		log.Printf("error loading environment variables: %s", err)
	}

	err = k.Unmarshal("", &instance)
	if err != nil {
		log.Fatalf("error unmarshalling config: %s", err)
	}

	log.Printf("following configuration is loaded:\n%+v", instance)

	return instance
}
