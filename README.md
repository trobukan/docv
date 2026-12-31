# Docv (visualizador de documentación)

`docv` es una herramienta de línea de comandos escrita en **Go** para leer en el navegador la documentación local de `/usr/share/doc`, mediante un servidor HTTP local.

## Requisitos
- Go 1.22 o superior
- Linux con `/usr/share/doc`
- `xdg-utils` (opcional, para abrir el navegador automáticamente)

## Compilación
```bash
make
# o bien
go build -o docv ./cmd/docv
```

## Uso
```bash
./docv [opciones] <nombre-del-doc>
./docv flatpak
./docv -port=9090 -no-browser flatpak
```

| Opción | Descripción | Valor por defecto |
|---|---|---|
| `-port` | Puerto del servidor | `8080` |
| `-no-browser` | No abre el navegador | `false` |

Para detener el servidor, presiona `Ctrl+C`.

## Selección del documento
`docv` abre el primer documento disponible en este orden:

1. `index.html` en la raíz del paquete.
2. `html/index.html` y luego `docs/index.html`.
3. `readme.html`.
4. El único archivo `.html` de la raíz, si hay exactamente uno.
5. `README.md`, `README.txt` y por último `README`.

Si ninguno coincide, se muestra el listado del directorio. Con `-no-browser`
se imprime la misma URL que se abriría en el navegador. Los archivos Markdown
se sirven sin convertirlos a HTML.

## Seguridad
El servidor escucha solo en `127.0.0.1` y rechaza rutas que salgan de `/usr/share/doc`.
