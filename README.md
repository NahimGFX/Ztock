# Ztock

Aplicación de escritorio para planificar inventario semanal de hasta tres empresas. Está diseñada para trabajar sin conexión y guardar la información localmente.

## Decisiones de diseño

- **Una pantalla principal de planificación:** el saldo por semana queda visible junto a sus necesidades y movimientos. Los productos se pueden localizar por nombre o cualquiera de sus códigos.
- **Palabras sencillas y acciones claras:** navegación lateral corta, acciones principales destacadas, formularios con etiquetas explícitas y confirmación para borrar.
- **Separación de datos:** producto, semana, necesidad, movimiento y configuración son entidades independientes. El saldo se deriva en orden de semana para evitar inconsistencias.
- **Inventario por empresa:** cada producto guarda un saldo inicial independiente para cada una de las tres empresas; el planificador parte del saldo correspondiente a la empresa seleccionada.
- **Respaldo antes de restaurar:** restaurar sustituye la base local; la aplicación pide confirmación y permite elegir el archivo.
- **Arquitectura por capas:** dominio, repositorios, servicios y adaptador de aplicación dejan la persistencia y la interfaz desacopladas.

## Requisitos

- Go 1.26+ para la versión actual de Wails v3.
- Node.js y npm.
- Wails CLI v3 (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0-nightly.20261205`). The CLI and runtime are pinned to the same release.
- WebView2 Runtime en Windows. SQLite se compila con un controlador puro Go, sin GCC ni CGO.

## Desarrollo

```powershell
wails3 dev
```

Para generar el ejecutable Windows, use `wails3 build`. El frontend, los enlaces TypeScript y el backend se compilan como parte de la tarea. El resultado es `bin/Ztock.exe`; la base de datos queda en la carpeta local de configuración del usuario.

> El soporte Wails v3 cambia entre versiones frecuentes. Revise la documentación oficial antes de actualizar el CLI: https://v3.wails.io/getting-started/installation/

## Estructura

```text
main.go                     Entrada Wails
internal/domain/            Entidades y reglas
internal/repository/        Persistencia GORM/SQLite
internal/service/            Casos de uso y validaciones
internal/app/                Fachada expuesta a Wails
frontend/src/                React, TypeScript y Mantine
```

## Esquema

`products`, `weeks`, `needs`, `movements` y `settings`. Necesidades tienen clave única producto/empresa/semana; movimientos tienen clave única producto/empresa/semana y guardan pedido y tránsito. El ID interno nunca forma parte de la vista.
# Ztock
