package services

import (
	"assignment-2/internal/utility/constants"
	"assignment-2/internal/utility/structs"
	"context"
	"fmt"
	"log"
	"sort"
	"time"

	"cloud.google.com/go/firestore"
)


/*
	CacheService: provides a generic caching mechanism backed by Firestore.
	It is used to reduce repeated calls to external APIs by caching responses
	with a configurable time-to-live (TTL).
*/
type CacheService struct{
	Client *firestore.Client
}


/*
	NewCacheService: creates a new CacheService using the provided Firestore client.
*/
func NewCacheService(c *firestore.Client) *CacheService{
	return &CacheService{
		Client: c,
	}
}



/*
	CacheGetorFetch: retrieves a cached item by key if it exists and has not expired.
	If the cache entry is missing or expired, the provided fetch function is executed,
	the result is stored in Firestore, and then returned.
*/

func (c *CacheService) CacheGetorFetch(ctx context.Context, key string, ttl time.Duration, fetchfunc func() (map[string]interface{}, error),) (map[string]interface{}, error) {


	docRef := c.Client.Collection(constants.CacheCollection).Doc(key)

    // Attempt to retrieve cached documen
	doc, err := docRef.Get(ctx)
	if err == nil{
		var item structs.CacheItem
		if err := doc.DataTo(&item); err != nil{
			log.Println("Failed to parse cache: ", err)
		}

	
		if time.Now().Before(item.ExpireAt){
			// Return cached data if still valid
			log.Println("Cache HIT: ", key)
			return item.Data, nil
			}
			log.Println("Cache EXPIRED: ", key)
		} else{
			log.Println("Cache MISS:", key)
		}
		
	 // Fetch fresh data if cache is missing or expired
	data, err := fetchfunc()
	if err != nil{
		return nil, err
	}
	 // Store fetched data in cache with expiration timestamp
	item2 := structs.CacheItem{
		Data:	data,
		ExpireAt: time.Now().Add(ttl),
	}

	_, err = docRef.Set(ctx, item2)
	if err != nil {
		log.Println("Failed to store item:", err)
	}

	return data, nil


}


/*
	FetchWeather: retrieves weather data for the given coordinates.
	The result is cached to avoid repeated calls to the weather API. Key is stored 
	with a unique name based on their coordiantes.
*/

func (c *CacheService)FetchWeather(ctx context.Context, s *DashboardService, lat, lon float64, ttl time.Duration,) (map[string]interface{}, error){
	key := fmt.Sprintf("weather:%2f:%2f", lat, lon)

	return c.CacheGetorFetch(ctx, key, ttl, func() (map[string]interface{}, error){
		weather, err := s.Meteo.GetWeather(ctx, lat, lon)
		if err != nil{
			log.Println("WRONG WITH GETWEATHER: ", err)
			return nil, err

		}
		return map[string]interface{}{
			"meanTemperature": weather.MeanTemperature,
			"meanPrecipitation": weather.MeanPrecipitation,
		}, nil
	})
}

/*
	FetchAir: retrieves air quality data for the given coordinates.
	The response is cached using latitude and longitude as part of unique key.
*/


func (c *CacheService)FetchAir(ctx context.Context, s *DashboardService, lat, lon float64, ttl time.Duration,) (map[string]interface{}, error){
	key := fmt.Sprintf("airquality:%f:%f", lat, lon)

	return c.CacheGetorFetch(ctx, key, ttl, func() (map[string]interface{}, error) {

		air, err := s.AirQuality.GetAirQuality(ctx, lat, lon)
		if err != nil{
			log.Println("AirQuality API error: ", err)
			return nil, err
		}

		return map[string]interface{}{
			"pm25": air.PM25,
			"pm10":	air.PM10,
			"level": air.Level,
		}, nil
	})
}


/*
	FetchCountry: retrieves country metadata based on ISO code.
*/

func (c *CacheService) FetchCountry(ctx context.Context, s *DashboardService, iso string, ttl time.Duration,) (map[string]interface{}, error){
	key := fmt.Sprintf("country:%s", iso)
	return c.CacheGetorFetch(ctx, key, ttl, func() (map[string]interface{}, error){
		country, err := s.Countries.GetByISO(ctx, iso)
		if err != nil{
			return nil, err
		}

		return map[string]interface{}{
			"name": 	country.Name,
			"capital":	country.Capital,
			"population": country.Population,
			"area": 	country.Area,
			"latitude":	country.Latitude,
			"longitude": country.Longitude,
			"currency": 	country.BaseCurrency,


		}, nil

})
}


/*
	FetchCurrency: retrieves exchange rates for a base currency and a list
	of target currencies. The target list is sorted to ensure right and consistent
	cache keys.
*/

func (c *CacheService) FetchCurrency(ctx context.Context, s *DashboardService, base string, target []string, ttl time.Duration,) (map[string]interface{}, error){
	sort.Strings(target)
	key := fmt.Sprintf("currency:%s:%v", base, target)

	return c.CacheGetorFetch(ctx, key, ttl, func() (map[string]interface{}, error){
		rates, err := s.Currency.GetRates(ctx, base, target)
		if err != nil{
			return nil, err
		}

		return map[string]interface{}{
			"base": base,
			"rates": rates,
		}, nil

})
}

