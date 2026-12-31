# docv

Lee la documentación que ya tienes instalada en Linux. `docv` abre un catálogo
de `/usr/share/doc` en tu navegador o te lleva directamente al manual de un
paquete. El catálogo y el lector de Markdown funcionan sin conexión.

[Descargas](https://github.com/trobukan/docv/releases) · [Tareas pendientes](https://github.com/trobukan/docv/milestone/1) · [Licencia MIT](LICENSE)

| Catálogo en modo oscuro | Lector Markdown en modo claro |
|---|---|
| [![Catálogo de paquetes con búsqueda y favoritos](docs/screenshots/catalog.png)](docs/screenshots/catalog.png) | [![README de btop en el lector](docs/screenshots/reader.png)](docs/screenshots/reader.png) |

## Inicio rápido

Descarga de **Releases** el archivo para Linux correspondiente a tu arquitectura
(`amd64` para `x86_64`, `arm64` para `aarch64`) y `checksums.txt`.
Por ejemplo, para `amd64`:

```bash
sha256sum --check --ignore-missing checksums.txt
tar -xzf docv_linux_amd64.tar.gz
./docv -version
./docv
```

Comprueba que el archivo descargado figure como válido antes de extraerlo.
También puedes abrir un paquete instalado, por ejemplo `./docv btop`.
Pulsa `Ctrl+C` en la terminal para detener el servidor.

**Estado alfa:** el lector integrado admite HTML y Markdown. La lectura de
texto plano con formato, archivos comprimidos, páginas man y GNU Info sigue
pendiente. El contenido disponible depende de tu distribución.

## Requisitos
- Go 1.27.5 o superior solo para compilar desde el código fuente
- Linux con `/usr/share/doc`
- `xdg-utils` (opcional, para abrir el navegador automáticamente)

## Compilación
```bash
make
# o bien
go build -o docv ./cmd/docv
```

`make` solo compila. Usa `make run` para abrir el catálogo o
`make run ARGS="-no-browser btop"` para pasar opciones y un paquete.
`make check` ejecuta `go vet`, las pruebas con `-race` y la compilación.
La detección de carreras requiere cgo y un compilador de C compatible.

Con `make install` se instala el binario en `~/.local/bin` sin usar `sudo`.
Puedes cambiar el destino con `PREFIX` o preparar un paquete con
`make install PREFIX=/usr DESTDIR="$PWD/pkg"`. Consulta `make help`
para ver todos los comandos.

## Uso
```bash
./docv [opciones] [nombre-del-doc]
./docv
./docv flatpak
./docv -port=9090 -no-browser flatpak
```

| Opción | Descripción | Valor por defecto |
|---|---|---|
| `-port` | Puerto del servidor | `8080` |
| `-no-browser` | No abre el navegador | `false` |
| `-version` | Muestra la versión y termina | `false` |

Con `-port=0` el sistema elige un puerto libre.

## Catálogo
Sin argumentos, `docv` abre el catálogo de `/usr/share/doc`. Pulsa `/` para
buscar por nombre y `Enter` para abrir el primer resultado. La navegación y
el buscador siguen visibles al desplazarte. Pulsa `docv` para volver al inicio
sin perder la búsqueda. Usa la estrella
para guardar favoritos y el botón del sol o la luna para cambiar el tema.
El navegador guarda el tema, los favoritos y los últimos 20 paquetes abiertos
en el almacenamiento local de cada puerto.

Los recursos se incluyen en el binario, incluida la tipografía
[JetBrains Mono](internal/web/static/OFL.txt). El catálogo funciona sin conexión.

## Selección del documento
`docv` abre el primer documento disponible en este orden:

1. `index.html` en la raíz del paquete.
2. `html/index.html` y luego `docs/index.html`.
3. `readme.html`.
4. El único archivo `.html` de la raíz, si hay exactamente uno.
5. `README.md`, `README.txt` y por último `README`.

Si ninguno coincide, se muestra el listado del directorio. Con `-no-browser`
se imprime la misma URL que se abriría en el navegador.

## Navegación del lector
En Markdown y HTML se muestran el paquete y la ruta. Pulsa `archivos` para
ver el contenido del paquete incluso si tiene un `index.html`. Si entraste
desde el catálogo, `← catálogo` recupera la vista, la búsqueda y la posición
guardadas en esa pestaña. El HTML local se abre en un marco aislado.

## Lector de Markdown
El catálogo y el acceso directo por paquete muestran los archivos `.md` y
`.markdown` de hasta 8 MiB con Goldmark. El lector ofrece tablas, un índice
desplegable cuando hay varios títulos y un botón para copiar bloques de código.
Chroma resalta los bloques con lenguaje reconocido sin conexión, en ambos temas.
Los bloques sin lenguaje, con lenguaje desconocido o de más de 64 KiB
se muestran como texto plano.
Conserva los enlaces relativos y las imágenes locales. Por seguridad y para
funcionar sin conexión, omite el HTML crudo y bloquea las imágenes externas.

## Seguridad
El servidor escucha solo en `127.0.0.1` y limita el acceso a `/usr/share/doc`.
El HTML local se muestra en un marco aislado, pero puede ejecutar scripts y
solicitar recursos externos. Abre documentación de fuentes de confianza.

## Estructura del proyecto

```text
cmd/docv/           Entrada de la CLI y arranque del servidor
internal/docs/      Selección del documento principal
internal/markdown/  Conversión a HTML y resaltado de código
internal/web/       Rutas HTTP, catálogo y lector
  templates/        Plantillas HTML
  static/           CSS, JavaScript y tipografía
```

Las pruebas viven junto al código de cada paquete. Go incorpora los recursos
web al compilar, así que basta con distribuir el binario `docv`.
