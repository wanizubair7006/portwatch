# portwatch

Small TCP port prober for checking a box after a firewall change. Prints open ports only.

    go build -o portwatch .
    ./portwatch -host 10.0.0.5 -from 1 -to 4096

Defaults to loopback and the first 1024 ports, 200 workers, 300ms timeout.
