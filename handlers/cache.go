package handlers

import (
	"assignment-2/internal/services"
	"assignment-2/internal/utility/constants"
	"assignment-2/internal/utility/structs"
	"context"
	"fmt"
	"log"
	"sort"
	"time"
)

//Trenger en parameter til
func (h *Handler) CacheGetorFetch(ctx context.Context, key string, ttl time.Duration, fetchfunc func() (map[string]interface{}, error),) (map[string]interface{}, error) {

	//prøv å hente dokumentet fra Firestore med key
	docRef := h.Client.Collection(constants.CacheCollection).Doc(key)

	doc, err := docRef.Get(ctx)

	if err == nil{
		var item structs.CacheItem
		if err := doc.DataTo(&item); err != nil{
			log.Println("Failed to parse cache: ", err)
		}

	
		if time.Now().Before(item.ExpireAt){
			log.Println("Cache HIT: ", key)
			return item.Data, nil
			}
			log.Println("Cache EXPIRED: ", key)
		} else{
			log.Println("Cache MISS:", key)
		}
		
	

	data, err := fetchfunc()
	if err != nil{
		return nil, err
	}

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

func FetchWeather(ctx context.Context, h *Handler, s *services.DashboardService, lat, lon float64, ttl time.Duration,) (map[string]interface{}, error){
	key := fmt.Sprintf("weather:%f:%f", lat, lon)

	return h.CacheGetorFetch(ctx, key, ttl, func() (map[string]interface{}, error){
		weather, err := s.Meteo.GetWeather(ctx, lat, lon)
		if err != nil{
			return nil, err
		}
		return map[string]interface{}{
			"meanTemperature": weather.MeanTemperature,
			"meanPrecipitation": weather.MeanPrecipitation,
		}, nil
	})
}

func FetchAir(ctx context.Context, h *Handler, s *services.DashboardService, lat, lon float64, ttl time.Duration,) (map[string]interface{}, error){
	key := fmt.Sprintf("airquality:%f:%f", lat, lon)

	return h.CacheGetorFetch(ctx, key, ttl, func() (map[string]interface{}, error) {

		air, err := s.AirQuality.GetAirQuality(ctx, lat, lon)
		if err != nil{
			return nil, err
		}
		//If no data exists

		return map[string]interface{}{
			"pm25": air.PM25,
			"pm10":	air.PM10,
			"level": air.Level,
		}, nil
	})
}

func FetchCountry(ctx context.Context, h *Handler, s *services.DashboardService, iso string, ttl time.Duration,) (map[string]interface{}, error){
	key := fmt.Sprintf("country:%s", iso)
	return h.CacheGetorFetch(ctx, key, ttl, func() (map[string]interface{}, error){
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

func FetchCurrency(ctx context.Context, h *Handler, s *services.DashboardService, base string, target []string, ttl time.Duration,) (map[string]interface{}, error){
	sort.Strings(target)
	key := fmt.Sprintf("currency:%s: %v", base, target)

	return h.CacheGetorFetch(ctx, key, ttl, func() (map[string]interface{}, error){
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

