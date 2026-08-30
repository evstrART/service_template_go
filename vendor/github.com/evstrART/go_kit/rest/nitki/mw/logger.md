# Request logging middleware

## What is it?

This is a middleware for fiber server to log requests

## Features

In `Config` you can set up given parameters:

|      **Parameter**     	|             **Usage**             	|
|:----------------------:	|:---------------------------------:	|
| **LogRequests**        	| Log requests or not               	|
| **WithUserAgent**      	| Add `user-agent` attribute to log 	|
| **WithRequestBody**    	| Log request body                  	|
| **WithRequestBodyLength** | Log request body length               |
| **WithRequestHeader**  	| Log request headers               	|
| **WithResponseBody**   	| Log response body                 	|
| **WithResponseBodyLength**| Log response body length              |
| **WithResponseHeader** 	| Log response headers              	|
| **WithUserID**         	| Add `user-uuid` attribute to log  	|
| **WithDeviceID**       	| Add device-id attribute to log    	|

## Usage

Pass preferred `logger.Config` to nitki.Config

Also, `logger.ProdConfig` and `logger.DebugConfig` are available