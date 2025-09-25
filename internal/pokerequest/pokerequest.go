package pokerequest

import (
	"encoding/json"
	"io"
	"net/http"
	pokecache "pokedexcli/internal/pokecache"
	"time"
)

var cache = pokecache.NewCache(60 * time.Second)

func GetPocemon(url string, T any) error {

	data, ok := cache.Get(url)

	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		bit, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		cache.Add(url, bit)
		data = bit
	}

	if err := json.Unmarshal(data, &T); err != nil {
		return err
	}
	return nil
}
