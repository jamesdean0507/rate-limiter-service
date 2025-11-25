# TLDR
I decided to implement a web server that exposes the class via rest API. The class itself works in an isolated environment and can be copied into other codebases. However, I liked packaging it as a web server because it gives us flexibility for usage and scaling. With one deployment of the micro service, any other service that needs a rate limiter can just call this api as needed. 

As it stands, I am caching an instance of the class for each user in program memory (RAM). This scales vertically well because we are not storing much in program memory. Thousands of users would only consume a few megabytes in the cache. Ultimately, more RAM implies more users. The downside to storing in program memory is that there is no persistant state (if the server were to be restarted, it would not recognize previous user ID's). Additionally, we could not scale horizontally with an in memory cache. 

If I could make an improvement, I would replace the in memory cache with a persistant state storage solution. This opens the door for horizontal scaling and better resource management. For example, if the cache was implemented over a service like redis or an SQL DB, we could deploy `n` web servers with a shared data source. Thus allowing us to serve unlimited traffic. 

# Rate Limiter Class
I chose to implement the class for the sliding window algorithm. While it is more complex than a fixed window solution, I thought the sliding window offered a better overall user experience.

Additionally, in the request handler for the initalize user API, I am switching into an environment variable called `RATE_LIMIT_ALGORITHM`. This allows us to implement new algorithms in the rate limiter class, and specify which implementation of the class should be used when the service is started. 

It's worth noting that my rate limiter implementation does work as a standalone package, without the web server. For example usage of the class by itself, examine the test file (`./rate_limiter/sliding_window_test.go`).

If I could make an improvement to the rate limiter class, I would create an implementation of fixed window and token bucket algorithms. Just so I could compare the algorithms and offer more flexibility in the web server.

:::note
The abstract data type for the class (`./rate_limiter/rate_limiter.go`) does not have a constructor listed in the interface. This is a standard pattern to abstract data types in go. Go separates construction from interface declaration, keeping things modular and testable.
:::

# How to Run
To execute the unit tests, run the following command from the top level of the project directory.

```bash
go test -v ./...
```

To run the web server, assuming you have go installed, simply execute the command below from the top level of the project direcotry.

```bash
go run main.go
```

Once the server is started, you should see a log like the one shown below,

```json
{"level":"info","msg":"Starting server at http://localhost:8080","time":"2025-06-04T12:34:10-05:00"}
```

# Calling the API
The web server exposes two API's. One for initializing the class, and another for checking the rate limit for a given user. 

If you prefer to use a client like postman instead of the curl requests shown below, I've included an export of the postman collection (`./RateLimiter.postman_collection.json`) that you may use to test the API.

## Initialize API
To initialize the class, execute the http POST request below. Feel free to change the values for `rate` and `time_window` in the request body.

```bash
curl --location 'http://localhost:8080/user' \
--header 'Content-Type: application/json' \
--data '{
    "rate": 5,
    "time_window": 60
}'
```

The response you get back will be structured like the json shown below. This is the user id associated with the instance of the class you just created. You will need the `id` value to complete the next API call.

```json
{
    "id": "090af460-6dd8-4ee5-8c7b-5b24b0c98b02"
}
```

## Check the Rate Limit
To check the rate limit, execute the http GET request below. For this to work, you will need to replace the placeholder `{user_id}` with the actual id that you recieve from the previous request.

```bash
curl --location 'http://localhost:8080/user/{user_id}'
```

This API does not return a json response. Instead, it uses http response codes to indicate a success/failure. The potential response codes are shown below

200 (StatusOK)                  -> Success, the supplied user has not exceeded their rate limit
429 (StatusTooManyRequests)     -> The user has exceeded their rate limit
500 (StatusInternalServerError) -> The server failed to cache the instance of the rate_limiter class
404 (StatusNotFound)            -> The provided user id was not found in the local cache
