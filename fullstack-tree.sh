#!/bin/bash
PROJECT_NAME=$1
FLAG=$2

# 1. CHECK IF NOT PARAMS EXISTING
if [[ -z "$PROJECT_NAME" ]]; then
  echo 'params not found'
  echo 'USAGE: fullstack-tree [project name] [--delete]'
  exit 1
fi

# 2. DELETE LOGIC
if [[ "$FLAG" == "--delete" ]]; then

  FILES_TO_REMOVE=$(find "Backend-${PROJECT_NAME}" "Frontend-${PROJECT_NAME}" "CLI-${PROJECT_NAME}" -type f 2>/dev/null)

  # Imprimimos los mensajes de advertencia
  echo "⚠️ Are you sure to delete entire file tree for project $PROJECT_NAME?"
  echo "files to be removed:"

  # Si la variable de archivos está vacía, avisamos. Si tiene archivos, los listamos.
  if [[ -z "$FILES_TO_REMOVE" ]]; then
    echo "  (Not existing files)"
  else
    # Usamos sed para añadir un guion "  - " delante de cada archivo y que quede bonito
    echo "$FILES_TO_REMOVE" | sed 's/^/  - /'
  fi

  echo ""
  # Pedimos confirmación al usuario
  read -p "Type 'y' to confirm or 'n' to cancel: " CONFIRMATION

  if [[ "$CONFIRMATION" == "y" || "$CONFIRMATION" == "Y" ]]; then
    echo "🗑️ Deleting structure for $PROJECT_NAME..."
    rm -rf "Backend-${PROJECT_NAME}" "Frontend-${PROJECT_NAME}" "CLI-${PROJECT_NAME}"
    echo "✅ Cleaned"
  else
    echo "🛑 Stopped"
  fi

# 3. CREATION LOGIC
else
  echo "🚀 Building structure for: $PROJECT_NAME..."

  mkdir -p "Backend-${PROJECT_NAME}" "Frontend-${PROJECT_NAME}" "CLI-${PROJECT_NAME}"

  # Estructura del Backend
  mkdir -p "Backend-${PROJECT_NAME}/src/"{config,controllers/validation,database/migrations,database/seeders,middlewares,models,routes}
  mkdir -p "Backend-${PROJECT_NAME}/tests"
  mkdir -p "Backend-${PROJECT_NAME}/public"

  touch "Backend-${PROJECT_NAME}/.env"
  touch "Backend-${PROJECT_NAME}/src/app.js"

  # Estructura del Frontend
  mkdir -p "Frontend-${PROJECT_NAME}/src/"{api/helpers,components,context,screens,styles}
  mkdir -p "Frontend-${PROJECT_NAME}/assets"

  # Estructura del CLI
  mkdir -p "CLI-${PROJECT_NAME}/src/"{commands,utils}
  touch "CLI-${PROJECT_NAME}/index.js"

  echo "✅ ¡Structure builded successfully!"
  tree .
fi
