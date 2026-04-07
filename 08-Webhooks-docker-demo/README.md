# Dockerized Webhooks demo

This demo uses the original webhooks demo to showcase principles of dockerization. To use those files, copy those into the Webhooks-docker-demo directory (or copy the original project files into this directory).

## Deployment using docker

### Building the server

The dockerfile for the server application is `Dockerfile`.

* Ensure that docker is installed (see instructions in course wiki)
* Build docker image by running `docker build -t webhooksserver .`
  * This command creates a docker image with the name webhooksserver.
  * Note that this and the following command may require `sudo` prefix if docker user is not part of sudo group.
* Instantiate container by running `docker run -d -p 8080:8080 --name webhooks-server webhooksserver`
  * This command creates a docker container (i.e., instantiates it from the image webhooksserver), binds it to port 8080 on the docker host and gives it the name webhooks-server.
  
The file `Dockerfile.server-multistage` showcases multistage building, in which the process of building images consists of two steps, with the first facilitating the compilation (builder image) and the second one (see next FROM statement) exclusively focusing on runtime execution. This leads to substantively smaller image sizes. Note the difference to the original Dockerfile to understand how multi-stage images are created.

### Building the client

The dockerfile for the client application is `Dockerfile.client`, which can be explicitly injected into the build using the following commands: 

* Build command: `docker build -t webhooksclient -f Dockerfile.client .`
  * The image name should not conflict with the server one.
* Run command: `docker run -d -p 8081:8080 --name webhooks-client webhooksclient`

Note that the client Dockerfile uses multistage building (similar to `Dockerfile.server-multistage`). 

## Webhooks Demo Functionality

The following functionality is the same as with the original demo. If running on docker, ensure to replace the host (here `localhost`) with the IP of your docker host (but it may in fact be `localhost` if you are running docker on your local machine).

### Registration

* Start `server.go` to provide webhook registry (localhost:8080/webhook)

* Start `client.go` (first review whether validation should be activated - see variable "validationLevel")

* To register webhook for the invocation of the client, send `POST` request to `localhost:8080/registration` with body

```
{
    "url": "http://localhost:8081/pathToBeInvoked",
    "event": "POST"
}
```

(Note: Take URL from console output when service is started - which deviates for validating version)

### Invocation

* Invoke `localhost:8080/invocation` with `POST` request and arbitrary content (can be plain text, JSON-formatted, etc.)

* Observe invocation of registered webhook (`client.go`)


### Exploration

Use external URLs to showcase the flexible use of webhooks, such as the following example:

* Get webhook URL from https://webhook.site/

* Register external webhook by sending `POST` request to `localhost:8080/registration` with body

```
{
    "url": "url from webhook.site",
    "event": "POST"
}
```

* Now invoke as described under `Invocation`.

Beyond this, explore the inner workings of validations. 

### Validation

Validation can occur based on URLs (`validationLevel = 1`), as well content (`validationLevel = 2`).

#### URL-based validation
In the first case (`validationLevel = 1`), hashing is used to generate an URL suffix that reflects security by obscurity principles in creating sufficient long URLs that make guessing challenging or impossible. Here, the generated URL (printed on the console during instantiation of the client) needs to be registered on the server webhook registration endpoint. 
* Note that this particular example uses hashes to be able to regenerate hashes based on a shared secret. An alternative implementation of URL-based security could be based on UUIDs. 

#### Content-based validation
The second case (`validationLevel = 2`) hashes the entire content. Here the essential aspect is that the content may well be visible by third parties, but the hashing can provide assurance of information integrity (i.e., that it hasn't been changed in the process of transmission).

## Exercises:
- Run with multiple webhooks (e.g., local and remote ones). Hint: To run multiple local webhooks, compile the client, and run with parameters `port` and `delay` (e.g., `client 8085 0` for running it on port 8085, but without any delay in execution upon message receipt). Ensure to choose different ports if running multiple clients to prevent conflicts (one port can only be bound by one instance).
- Implement mechanism for deletion of webhook
- Create unique identifiers for registered webhooks
- Explore the purpose of goroutines when calling CallUrl (from the server handler) when invoking blocking (e.g., sleeping) clients.
