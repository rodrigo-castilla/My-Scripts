#!/bin/bash

# Definimos el puerto
PUERTO=8080

echo "Servidor iniciado en http://localhost:$PUERTO"

# Bucle infinito para aceptar conexiones
while true; do
  # Usamos netcat para escuchar una vez (-l)
  # Creamos una respuesta HTTP manual
  {
    echo -ne "HTTP/1.1 200 OK\r\nContent-Type: text/html\r\n\r\n"
    echo "<h1>¡Hola desde mi script en Bash!</h1><p>Estás viendo un proceso real en el puerto $PUERTO</p>"
  } | nc -l -p $PUERTO -q 1
done
