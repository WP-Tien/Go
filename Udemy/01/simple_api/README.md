# cmd

- openssl req -x509 -newkey rsa:2048 -nodes -keyout key.pem -out cert.pem -days 365
- openssl genpkey -algorithm RSA -out server.key -pkeyopt rsa_keygen_bits:2048
- openssl req -new -x509 -key server.key -out server.crt -days 365