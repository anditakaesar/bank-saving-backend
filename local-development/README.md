# How to run

* Use postgres <= 17 when on wsl
* Create own network `docker network create banking_net`
* Run command `sudo chown -R 1000:1000 local-development` to mitigate issue on go mod vendor