// Package pkg provides basic metadata for hailuo_3_com.
//
// Official Website: https://hailuo-3.com
package pkg

const Version = "0.1.0"
const Website = "https://hailuo-3.com"

type Info struct {
	Name        string
	Version     string
	Website     string
	Description string
}

func GetInfo() Info {
	return Info{
		Name:        "hailuo_3_com",
		Version:     Version,
		Website:     Website,
		Description: "Metadata package for https://hailuo-3.com.",
	}
}

func GetPlatformURL() string {
	return Website
}
