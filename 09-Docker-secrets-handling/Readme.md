# Handling of volume content from docker

This demo showcases how to build docker containers using docker compose with volumes that hold persistent data. This can ensure 
the persistence of data across containers, possibly even shared (not part of the demo), or a lightweight approach
to using credentials.

The demo further showcases how variable values can be held in a not-to-be-versioned (!) .env file (the file is only here to showcase the demo, of course), whose values are resolved at 
build time and injected into the created image without appearing in any of the build files.

**Note:** that this demo is meant to be run with *docker compose*, not just *docker*. 
It will also not work if you run the main file locally directly, since this approach explicitly relies on the docker compose configuration.

# Deployment

* Install docker and docker compose (see instructions in wiki)

* Build and deploy using `docker compose up -d` (may need to use `sudo` if docker has not been added to sudo group).
  * Use `docker compose down` to stop the container once you want to.
  * If you want to modify the code and make a clean rebuild (docker compose caches build files), use `docker compose up -d --build`.

* The demo runs on port 8000 on the host (and internally redirects to port 8080 -- see compose.yml for port configuration). Mind security groups ;)

* The demo has two handlers: 
  * Endpoint `/fileaccess` shows an example of how to directly access file content based on a known location and printing it. This is useful if you need to access full files.
  * Endpoint `/envvariable` shows the injection of filenames (or any other form of secret such as passwords) via environment variables, allowing for a flexible configuration.
  * Please review the corresponding handler code to see how they work! 

* To inspect the file system (e.g., to see where the files lie), use `sudo docker exec -t -i name-of-running-container /bin/bash` You can now navigate inside the container using the usual bash commands to explore the filesystem.
