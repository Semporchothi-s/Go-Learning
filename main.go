// Singleton
package main

import (
	"fmt" 
	"sync"
)

type Config struct{
	Host string 
	Port int
}

var(
	cfg *Config
	once sync.Once
)

func GetConfig() *Config {
	once.Do(func() {

		cfg = &Config{
			Host: "localhost",
			Port: 8000,
		}
	})

return cfg
}

func main(){
	c1 := GetConfig()
	c2 := GetConfig()
	fmt.Printf("%p %v\n%p %v\n", c1, c1, c2, c2)
		
}