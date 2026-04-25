#!/bin/bash

echo "Esperando a que radxa-zero3.local esté en línea..."

# Mientras el ping falle (no haya conexión)...
while ! ping -c 1 -W 1 10.42.0.2 >/dev/null 2>&1; do
    # Espera 1 segundo antes de volver a intentar
    sleep 1
done

echo -e "\n======================================"
echo "¡Dispositivo encontrado! Conectando..."
echo -e "======================================\n"

# Cuando el bucle termina, ejecuta el SSH
ssh radxa@10.42.0.2
