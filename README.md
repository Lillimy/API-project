# assignment-2

## Description
This project implements a RESTful web service in Go that provides configurable environmental and air quality dashboards. 
Users can register dashboard configurations for specific countries and retrieve aggregated live data from multiple external APIs.

The service persists all configurations, API keys, and webhook registrations using Firebase Firestore, ensuring that data survives service restarts. 
It also includes a webhook-based notification system that triggers on lifecycle events (such as configuration creation, updates, and deletion) and on threshold-based conditions when live data crosses user-defined limits.

To ensure efficient use of external APIs, the system applies caching strategies to reduce repeated requests and minimize load on upstream services. 
The application is containerized using Docker and designed for deployment on an IaaS platform.

Overall, the system demonstrates integration of multiple APIs, persistent state management, event-driven notifications, and efficient backend design in Go.

## External APIs

The service integrates multiple external APIs to populate environmental dashboards. Each API is used selectively to retrieve only the required data, with a focus on minimizing the number of outbound requests.

### APIs Used

* **REST Countries API**
  Provides country metadata including capital, population, area, and geographic coordinates.

* **Open-Meteo API**
  Provides weather forecast data used to calculate mean temperature and precipitation values.

* **OpenAQ API (v3)**
  Provides air quality data (PM2.5 and PM10) from monitoring stations. Data is aggregated across stations within a 50 km radius of the country’s coordinates.

* **Nominatim (OpenStreetMap)**
  Used for geolocation lookups when resolving coordinates. Requests include a proper `User-Agent` header and respect the 1 request per second rate limit.

* **Currency API**
  Provides exchange rates from the country’s base currency to selected target currencies.

### Efficiency Considerations

To comply with assignment requirements and avoid excessive load on upstream services API calls were minimized to at most one query per dashboard request.
Extra care was taken with the Open-Meteo and the Nominatim APIs

## Third-Party Libraries
The project primarily uses Go's standard library and the Firebase Firestore SDK.

The following additional library were used:
- github.com/joho/godotenv  
  Used for loading environment variables during local development. This allows easy configuration without hardcoding sensitive values.

## Setup

### Endpoints
All endpoints are available under:
`/envdash/v1`

Main groups:
- `/auth/` – manage API keys
- `/registrations/` – store dashboard configs
- `/dashboards/` – retrieve live data
- `/notifications/` – webhook subscriptions
- `/status/` – system health

---

### Environment Variables (.env)
Create a `.env` file containing every field from the example.env file.

### Deployment
Firslty clone the git repo with (Set up an ssh key if not done before):
`git clone git@git.gvk.idi.ntnu.no:course/prog2005/prog2005-2026-workspace/amandavn/assignment-2.git`
Do `go mod tidy` to ensure it works for you.

To access the the functionality you can use postman, your terminal and/or your browser

#### Local deployment

Do `go get github.com/joho/godotenv` then.
Simply run your program with `go run ./cmd/main.go`

In your browser you can use
http://localhost:8080 + `/envdash/v1`+ desired endpoint

Se how to access endpoints below.

#### Deployment on Docker

To deploy on docker you first need to install docker. Tutorial for ubuntu here: https://docs.docker.com/engine/install/ubuntu/#install-using-the-repository
Use apt repository.

When docker is installed install docker compose with:
`docker compose version`

To avoid having to use sudo add ubuntu to docker group before restarting:
```
sudo groupadd docker
sudo usermod -aG docker ubuntu
```

##### Getting it running
Move into the directory that you cloned.
Run:
`docker compose build`

When that is done run:
`docker compose up -d`

Now you can access the instance with:
`http://FLOATING_IP-OF-MACHINE:8080/envdash/v1 + endpoint`

---

## Authentication

Used to access all protected endpoints.

### Create an API Key
**POST** `/envdash/v1/auth/`

**Input**
```json
{
  "name": "client-a",
  "email": "a@example.com"
}
```
**Output**
{
"key": "sk-envdash-123"
}

### Using the API Key
Include the key in all requests:
For postman add: `X-API-Key: sk-envdash-123` in the header fielt.

### Delete an API Key
**POST** `/envdash/v1/auth/{id}`

**Output**
`204 No Content`

## Registrations Endpoint
Used for mannaging and storing configurations in Firebase. Each configuration specifies a country and which environment features to display. 

### Create a registration
**POST** `/registrations/`

Register a new dashbaord configuration and generates a unique ID and a timestamp


**Example request**
```json
  {
   "country": "Norway",
   "isoCode": "NO",
   "features": {
      "temperature": true,
      "precipitation": true,
      "airQuality": true,
      "capital": true,
      "coordinates": true,
      "population": true,
      "area": true,
      "targetCurrencies": ["EUR", "USD", "SEK"]
}
}
```

Responds body will be (201 Created):
```json
{
    "id": "ZdKM5TLELc7UkXCAeuWP",
    "lastChange": "20260417 11:03"
}
```

### Retrive all configuration
**GET** `/registrations/`

Retrives all configuration stored in Firebase

**Response(200 OK)**

```json
[
  {
    "id": "abce1",
    "country": "Norway",
    "isoCode": "NO"
  }
]
```

### Retrieve a specific registration
**GET** `/registrations/{id}`

Retrieves a specific configuration by ID

**Response(200 OK)**

```json
[
  {
    "id": "abce1",
    "country": "Norway",
    "isoCode": "NO"
  }
]
```

### Replace a configuration
**PUT** `/registrations/{id}`

Replaces a specifies configuration and updates timestamp. 

Response
- 200 OK


### Delete configuration
**DELETE** `/registrations/{id}`

Deletes a specific configuration by ID

Response
- 204 No Content


### Returns headers only 
**HEAD** `/registrations/`

Returns headers for all stored configuration

```json
X-Registrations-Count: 5
```

## Dashboards Endpoint
Used to retrieve a fully populated dashboard based on a stored configuration. Data is fetched from external APIs and aggregated into a single response.

### Retrieve a dashboard
**GET** `/dashboards/{id}`

Retrieves live environmental data based on the configuration stored under the given ID.
`{id}` being a already registered configuration

**Response (200 OK)**
```json
{
  "country": "Norway",
  "isoCode": "NO",
  "features": {
    "temperature": -1.2,
    "precipitation": 0.8,
    "airQuality": {
      "pm25": 8.4,
      "pm10": 14.2,
      "level": "Good"
    },
    "capital": "Oslo",
    "coordinates": {
      "latitude": 62.0,
      "longitude": 10.0
    },
    "population": 5379475,
    "area": 323802.0,
    "targetCurrencies": {
      "EUR": 0.087701,
      "USD": 0.095184,
      "SEK": 0.978272
    }
  },
  "lastRetrieval": "20260417 12:15"
}
```
### Behavior
- Only features enabled in the registration are included in the response
- Weather values are calculated as mean values from forecast data
- Air quality is aggregated across nearby monitoring stations
- Currency values are returned for selected target currencies
- lastRetrieval reflects the current server time when the request is processed

### Errors
- 404 Not Found – if the registration ID does not exist
- 500 Internal Server Error – if required data cannot be retrieved


## Notifications (Webhooks)
This endpoint allows users to register webhook subscriptions that are triggered by specific events in the system. Webhooks enable real-time notifications to external systems when changes occur or when live data crosses defined thresholds.

All webhook registrations are stored in Firebase Firestore and persist across service restarts. The stored registrations are retrieved from Firebase for event matching and webhook execution.

### Register a new webhook
**POST** `/envdash/v1/notifications/`

Register a new webhook and store the configuration in Firebase Firestore.

**Lifecycle event example:**
```json
  {
  "url": "https://webhook.site/your-id",
  "country": "NO",
  "event": "INVOKE"
}
```
**Threshold event example:**
```json
  {
  "url": "https://webhook.site/your-id",
  "country": "NO",
  "event": "THRESHOLD",
  "threshold": {
    "field": "pm25",
    "operator": ">",
    "value": 35.0
  }
}
```

**Response (201 Created):**

On successful registration:
```json
{
  "id": "kDwvOIcsueiwe"
}
```


### Retreive all registered webhooks
**GET** `/envdash/v1/notifications/`

Returns a list of all registered webhook subscriptions.

**Response (200 OK):**
```json
[
  {
    "id": "kDwvOIcsueiwe",
    "event": "INVOKE",
    "country": "NO"
  }
]
```

### Retreive a specific webhook
**GET** `/envdash/v1/notifications/{id}`

Retrieves a specific webhook registration by its ID.

**Example:**

Send a GET request in Postman with url:
`/envdash/v1/notifications/kDwvOIcsueiwe`

**Response (200 OK):**
```json
{
  "id": "kDwvOIcsueiwe",
  "url": "https://webhook.site/your-id",
  "country": "NO",
  "event": "INVOKE"
}
```

### Delete a webhook
**DELETE** `/envdash/v1/notifications/{id}`

Deletes a webhook registration.

**Delete a webhook example:**

Send a DELETE request in Postman with url: 
`/envdash/v1/notifications/kDwvOIcsueiwe`

Response:

`204 No Content` on success



### Event types

Webhooks can be triggered by two categories of events:

**Lifecycle events**  
Triggered by system actions:
- REGISTER – A new configuration is created  
- CHANGE – A configuration is updated  
- DELETE – A configuration is deleted  
- INVOKE – A dashboard is retrieved  

**Threshold events**  
Triggered when live data crosses a user-defined threshold during dashboard retrieval.

Supported threshold fields:
- pm25
- pm10
- temperature
- precipitation

### Testing
- https://webhook.site/ 
  - To inspect incoming webhook requests without implementing your own receiver
- Postman  
  - To send POST, GET, and DELETE requests to the API

**How it works:**
- When an event occurs, the system checks all registered webhooks stored in Firebase
- Webhooks matching the event type and country are triggered
- One HTTP POST request is sent per matching webhook
- Delivery is best-effort (failures are logged but not retried)
- If a threshold is defined for a field that is not enabled in the dashboard configuration, the webhook will never be triggered.

**Typical workflow:**
1. Register a webhook using Postman
2. Trigger an event (e.g., retrieve a dashboard)
3. Verify that the webhook is received on webhook.site


## Status Endpoint
Provides an overview of system health and availability of all dependent services.

### Get service status
**GET** `/status/`

Returns the current status of all external APIs and internal services.

**Response (200 OK)**
```json
{
  "countries_api": 200,
  "meteo_api": 200,
  "openaq_api": 200,
  "nominatim_api": 200,
  "currency_api": 200,
  "notification_db": 200,
  "webhooks": 4,
  "version": "v1",
  "uptime": 3612
}
```

### Behavior
- Each external API is checked using lightweight requests
- The Firestore database is checked for availability
- webhooks shows the number of registered webhook subscriptions
- uptime is the number of seconds since the service started

### Errors
- 500 Internal Server Error – returned if one or more critical dependencies are unavailable


## Caching Strategy

To reduce repeated request to external APIs and improve response time. Cache uses Firestore to stored request into keys. Before calling an external API service, will dashboard check if cached data already exists. Each cache entry has a configurable TTL and when the TTL expires, the next request refreshes the cached data.

### How it works

Each cache entry contains:
-	Data – the stored API response
-	ExpireAt – a timestamp indicating when the cache entry becomes invalid

If a valid cache entry exists:
-	Cached data is returned (**Cache HIT**)

If no cache entry exists or it has expired:
-	Data is fetched from the API
-	The result is stored in Firestore
-	New data is returned (**Cache MISS/EXPIRED**) 

### Cache resources 

The type of external data cached:
-	Air quality data
-	Country data
-	Currency exchange rates
-	Weather data

### Cache keys

Unique keys are generated and are based on request parameters. In Firestore database once the key has expired it will not automatically get deleted, but a new once generates.

**Examples:**
```text
weather:63.4305:10.3951
airquality:63.4305:10.3951
country:NO
currency:NOK:[EUR USD SEK]
```

## Group Organization and Contributions

The project was completed as a group of 3 people. Work was divided bases on responsibility of each endpoint. 

Lillian
- Status endpoint
- Dashboard endpoint
- Auth endpoint
- Deployment on Docker
- Testing
- Documentation of "owned" endpoints and deployment

Amanda:
- Notifications (webhooks) endpoint
- Webhook event system (lifecycle + threshold triggers)
- Webhook execution logic (HTTP POST to registered URLs)
- Testing of webhook functionality using Postman and webhook.site
- Documentation of notification system

Najmo:
- Registration endpoints
- Cache implementation on Firebase
- Firestore integration and connection
- Testing of registration
- Documentation of registration system

## Known Issues
- **Air quality radius limited to 25 km** 
  due to OpenAQ API constraints (spec requires 50 km)  
- **Air quality responses are not cached**, 
  increasing external API usage  
- **No automatic cache eviction** 
  (TTL is not configurable via environment variables)  
- **Webhook delivery is synchronous**, 
  which may impact performance under load  
- **Partial upstream failures are not always explicitly indicated in responses**  
- **Webhook delivery**  
  Webhook calls are best-effort. Failures are logged but do not retry or block responses.
- **Duplicate webhook triggers**  
  If multiple webhooks match the same event and conditions, multiple POST requests are sent. This may lead to duplicate notifications for similar       configurations.

- **Limited threshold operators**  
  Threshold comparisons currently support `>`, `<`, `>=`, and `<=`, but equality comparison (`==`) is not implemented.
