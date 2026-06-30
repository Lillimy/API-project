package structs

import "time"


/*
	Registration represents a country registration configuration.
	
*/
type Registration struct {
	ID 		string 		`firestore:"-" json:"id",omitempty` //makes sure that ID is not shown in the registration
	Country  string   `firestore:"country" json:"country"`
	IsoCode  string   `firestore:"isoCode" json:"isoCode"`
	Features Features `firestore:"features" json:"features"`
	LastChange time.Time `firestore:"lastChange" json:"lastChange"`
}


/*
	Features represents a set of optional data features that can be
	enabled or disabled for a registration.
*/

type Features struct {
	Temperature      bool     `firestore:"temperature" json:"temperature"`
	Precipitation    bool     `firestore:"precipitation" json:"precipitation"`
	AirQuality       bool     `firestore:"airQuality" json:"airQuality"`
	Capital          bool     `firestore:"capital" json:"capital"`
	Coordinates      bool     `firestore:"coordinates" json:"coordinates"`
	Population       bool     `firestore:"population" json:"population"`
	Area             bool     `firestore:"area" json:"area"`
	TargetCurrencies []string `firestore:"targetCurrencies" json:"targetCurrencies"`
}



