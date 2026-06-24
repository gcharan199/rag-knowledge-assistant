# HTTP Status Codes

The Hypertext Transfer Protocol (HTTP) defines status codes that a server
returns in response to a client's request. They are grouped into five classes.

## Successful responses (2xx)

The status code 200 means OK: the request succeeded. The status code 201 means
Created and is returned when a request has been fulfilled and a new resource has
been created as a result.

## Redirection (3xx)

The status code 301 means Moved Permanently: the requested resource has been
assigned a new permanent URI.

## Client errors (4xx)

The status code 404 means Not Found: the server cannot find the requested
resource. The status code 401 means Unauthorized: authentication is required and
has failed or has not been provided. The status code 429 means Too Many Requests:
the user has sent too many requests in a given amount of time (rate limiting).

## Server errors (5xx)

The status code 500 means Internal Server Error: a generic error message
returned when an unexpected condition was encountered. The status code 503 means
Service Unavailable: the server is not ready to handle the request, often due to
maintenance or overload.
