package main

type Config struct {
	Distros map[string]Distro `yaml:"distros" mapstructure:"distros"`
	Repo string `yaml:"repo" mapstructure:"repo"`
}

type Distro struct {
	Versions []string `yaml:"versions" mapstructure:"versions"`
	Tools    []Tool   `yaml:"tools" mapstructure:"tools"`
	Tags    []string `yaml:"tags" mapstructure:"tags"`
}

type Tool struct {
	Name     string   `yaml:"name" mapstructure:"name"`
	Tag 	string   `yaml:"tag" mapstructure:"tag"`
	Versions []string `yaml:"versions" mapstructure:"versions"`
}
