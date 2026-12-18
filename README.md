# KubeOps

Interfaz de terminal para monitorear y operar clusters de Kubernetes, hecha en Go con
[Bubble Tea](https://github.com/charmbracelet/bubbletea). Reúne en una sola pantalla lo que
normalmente se consulta con muchos comandos de `kubectl`: cargas de trabajo, pods, logs,
eventos, consumo, nodos y port-forward.

## Contenido

- [Qué hace](#qué-hace)
- [Instalación](#instalación)
- [Primer uso](#primer-uso)
- [Cómo se usa](#cómo-se-usa)
- [Teclas](#teclas)
- [Seguridad](#seguridad)
- [Solución de problemas](#solución-de-problemas)
- [Desarrollo](#desarrollo)
- [Publicar una versión](#publicar-una-versión)

## Qué hace

- **Contexto y namespace:** cambia de context y de namespace, con búsqueda.
- **Cluster y nodos:** información del cluster y estado y consumo de cada nodo.
- **Cargas de trabajo:** Deployments, StatefulSets, DaemonSets y CronJobs en recuadros
  separados, con su estado y búsqueda. Cada una muestra sus recursos asociados y un diagrama.
- **Pods:** logs en vivo y del contenedor anterior (pausa, ajuste de línea, descarga), shell
  y consumo de CPU y memoria.
- **Eventos, pods y métricas:** se refrescan cada 5 segundos.
- **Port-forward:** a pods, con varios túneles abiertos a la vez.
- **ConfigMaps y Secrets:** con filtro por llave. Los valores de los secrets aparecen ocultos.
- **Conexión:** la barra de estado muestra si hay conexión; `r` reintenta y los errores de
  red se explican en lenguaje claro.
- **Ratón:** clic para enfocar una sección (se apaga con `m`).

## Instalación

### Requisitos en cada máquina

| Requisito | Para qué |
|---|---|
| Un kubeconfig (`KUBECONFIG` o `~/.kube/config`) | conectarse a los clusters |
| `kubectl` en el `PATH` | abrir un shell dentro de un pod |
| `metrics-server` en el cluster | la pestaña Top (CPU y memoria) |
| Terminal con colores y UTF-8 | iTerm2, Terminal.app, Windows Terminal, etc. |

### Opción 1: script de instalación (macOS y Linux, la más sencilla)

```bash
curl -fsSL https://raw.githubusercontent.com/contreras-wk/kubeops/main/install.sh | bash
```

Detecta tu sistema y arquitectura, descarga la última versión, la instala en
`~/.local/bin` (sin `sudo`; con `INSTALL_DIR=<carpeta>` eliges otra) y, en macOS, quita la cuarentena y
firma el binario localmente para que el sistema no lo bloquee. Para una versión concreta,
agrega `-s v1.1.0` después de `bash`. Si `~/.local/bin` no está en tu `PATH`, el script lo
agrega a `~/.zshrc` (o al archivo de tu shell) y te pide abrir una terminal nueva; con
`NO_MODIFY_PATH=1` no toca ese archivo y solo muestra la línea para que la agregues tú.

Si el repositorio es privado, `curl` no puede leer el script. Con la CLI de GitHub
(`gh auth login` una sola vez):

```bash
gh api repos/contreras-wk/kubeops/contents/install.sh --jq .content | base64 -d | bash
```

o clona el repositorio y ejecuta `./install.sh`. El script usa `gh` automáticamente si tiene
sesión.

### Opción 2: binario de GitHub Releases (manual)

Cada versión publica binarios ya compilados en la página de
[Releases](https://github.com/contreras-wk/kubeops/releases). No hace falta tener Go.

Elige el archivo según tu sistema:

| Sistema | Archivo |
|---|---|
| macOS con Apple Silicon (M1/M2/M3…) | `kubeops_<versión>_darwin_arm64.tar.gz` |
| macOS con Intel | `kubeops_<versión>_darwin_amd64.tar.gz` |
| Linux x86_64 | `kubeops_<versión>_linux_amd64.tar.gz` |
| Linux ARM64 | `kubeops_<versión>_linux_arm64.tar.gz` |
| Windows x86_64 | `kubeops_<versión>_windows_amd64.zip` |

En macOS o Linux (ejemplo: macOS Apple Silicon, versión 1.1.0):

```bash
# 1. Descarga y descomprime
curl -LO https://github.com/contreras-wk/kubeops/releases/download/v1.1.0/kubeops_1.1.0_darwin_arm64.tar.gz
tar -xzf kubeops_1.1.0_darwin_arm64.tar.gz kubeops

# 2. Colócalo en una carpeta del PATH
mkdir -p ~/.local/bin && mv kubeops ~/.local/bin/

# 3. Ejecútalo
kubeops
```

Si el repositorio es privado, `curl` no podrá descargarlo; usa la CLI de GitHub:

```bash
gh release download v1.1.0 --repo contreras-wk/kubeops --pattern '*darwin_arm64*'
```

En macOS, si el sistema bloquea el binario ("killed" o "no se puede verificar"):

```bash
xattr -cr ~/.local/bin/kubeops
codesign --force --sign - ~/.local/bin/kubeops
```

En Windows, descomprime el `.zip` y deja `kubeops.exe` en una carpeta que esté en el `PATH`.

Para verificar la descarga, compárala contra el `checksums.txt` de la misma versión:

```bash
shasum -a 256 -c checksums.txt --ignore-missing
```

### Opción 3: `go install`

Para quien ya tiene Go 1.26.5 o superior:

```bash
go install github.com/contreras-wk/kubeops@latest      # o @v1.1.0 para fijar versión
```

El binario queda en `$(go env GOPATH)/bin` (normalmente `~/go/bin`); ese directorio debe
estar en el `PATH`. Si el repositorio es privado, cada máquina necesita acceso a GitHub y:

```bash
export GOPRIVATE=github.com/contreras-wk/*
```

Un binario instalado así muestra la versión `dev` en la barra.

### Opción 4: compilar desde el código

```bash
git clone https://github.com/contreras-wk/kubeops.git
cd kubeops
go build -o kubeops .
```

Para que la barra muestre una versión en lugar de `dev`:

```bash
go build -ldflags "-X github.com/contreras-wk/kubeops/internal/tui.version=v1.1.0" -o kubeops .
```

### Actualizar y desinstalar

- **Actualizar:** repite la instalación con la versión nueva; el binario se reemplaza.
- **Desinstalar:** borra el binario (`rm ~/.local/bin/kubeops`). KubeOps no guarda
  configuración propia; lo único que escribe son las descargas de logs en `~/Downloads`.

## Primer uso

```bash
kubeops
```

Usa el kubeconfig y el context activos. Si la barra de estado indica un problema de
conexión, comprueba que `kubectl get nodes` funcione desde la misma terminal: KubeOps usa
las mismas credenciales.

Para usar otro kubeconfig:

```bash
KUBECONFIG=~/otro-config kubeops
```

## Cómo se usa

La pantalla tiene, de arriba abajo:

1. **Barra de estado:** nombre y versión, estado de la conexión y modo del ratón.
2. **Cabecera:** selector de context, selector de namespace y los botones de cluster y ayuda.
3. **Cuerpo:** a la izquierda, cuatro recuadros (Deployments, StatefulSets, DaemonSets y
   CronJobs); a la derecha, el panel de detalle con pestañas.
4. **Atajos:** las teclas disponibles, siempre visibles al pie.

Funcionamiento básico:

- **Navegar:** `1`-`7` saltan directo a una sección y `tab` cambia el foco. La sección activa
  se reconoce por su borde grueso morado.
- **Elegir una carga:** en un recuadro de la lista, `enter`. El panel muestra sus pestañas:
  Resumen, Diagrama, Pods, Top, Eventos, Red y Config (`←/→` para cambiar).
- **Logs de un pod:** en la pestaña Pods, elige el pod y el contenedor. Un clic en los logs
  los pausa para poder leer; `espacio` pausa o reanuda.
- **Buscar:** `/` filtra la lista; en ConfigMaps y Secrets filtra por llave.
- **Port-forward:** `t` sobre un pod abre un túnel a `localhost`; `P` lista los túneles.
- **Pantalla completa:** `f` agranda el panel de detalle.

## Teclas

Dentro de la app, `?` muestra la ayuda completa.

| Tecla | Acción |
|---|---|
| `1`-`7` | ir a una sección |
| clic | enfocar una sección |
| `m` | apagar o encender el ratón |
| `tab` | cambiar foco |
| `enter` | abrir o elegir |
| `esc` | cerrar o volver |
| `←/→` | cambiar de recuadro (en la lista) o de pestaña (en el panel) |
| `/` | buscar en la lista |
| `f` | panel en pantalla completa |
| `r` | reintentar la conexión |
| `n` | cluster y nodos |
| `t` | port-forward al pod elegido |
| `P` | lista de port-forwards |
| `?` | ayuda |
| `ctrl+c` | salir (es la única forma de salir) |

## Seguridad

- **Casi todo es de lectura:** KubeOps consulta recursos y no los modifica. Las únicas
  acciones con efecto son abrir un shell en un pod y los port-forward.
- **Secrets:** los valores se muestran ocultos y se revelan de uno en uno; vuelven a
  ocultarse al salir de la sección. No se pueden descargar.
- **Port-forward:** solo escucha en `localhost`, nunca en la red.
- **Descarga de logs:** se guardan en `~/Downloads` con permisos `0600` (solo tu usuario).
  Los logs pueden contener datos sensibles; trátalos como tales.
- **Credenciales:** se usan las de tu kubeconfig; KubeOps no las guarda ni las envía a otro
  lado. Solo verás lo que los permisos RBAC de tu usuario permitan.

## Solución de problemas

| Síntoma | Qué revisar |
|---|---|
| La barra indica error de conexión | `kubectl get nodes` en la misma terminal; VPN; credenciales vencidas. `r` reintenta. |
| La pestaña Top está vacía | el cluster necesita `metrics-server` (`kubectl top pods` debe funcionar). |
| El shell del pod no abre | `kubectl` debe estar en el `PATH`; el contenedor necesita `sh` o `bash`. |
| Colores o bordes raros | usa una terminal con UTF-8 y 256 colores. |
| El clic interfiere con tu terminal | `m` apaga el ratón. |
| macOS: `killed` o "no se puede verificar" | `xattr -cr <binario>` y `codesign --force --sign - <binario>` (el script de instalación ya lo hace) |
| `go install` falla con 404 o permisos | repositorio privado: configura `GOPRIVATE` y el acceso a GitHub. |

## Desarrollo

```bash
go run .          # ejecutar
go vet ./...      # análisis estático
go test ./...     # pruebas
```

### Estructura

```
main.go                arranca la aplicación
internal/kube          consultas a Kubernetes; no depende de la interfaz
internal/tui           pantallas y componentes de Bubble Tea
install.sh             script de instalación para macOS y Linux
.goreleaser.yaml       cómo se construyen los binarios de cada versión
.github/workflows      pruebas en cada push y publicación de releases
```

Las pruebas de `internal/kube` usan un clientset falso, así que no necesitan un cluster.
Las de `internal/tui` prueban el modelo de Bubble Tea sin una terminal real.

### Convenciones

- `internal/kube` no importa nada de `internal/tui`: la lógica de Kubernetes se prueba sin
  interfaz.
- Los colores y marcos compartidos viven en `internal/tui/estilos.go`.
- Cada pantalla es un archivo en `internal/tui` con su propio estado y su `Update`/`View`.

## Publicar una versión

El proceso es automático: al subir un tag `vX.Y.Z`, GitHub Actions corre las pruebas,
compila para Linux, macOS y Windows (amd64 y arm64) y crea el release con los binarios y
`checksums.txt`.

```bash
git tag -a v1.1.0 -m "KubeOps v1.1.0"
git push origin v1.1.0
```

El tag se inyecta en el binario al compilar, así que la versión de la barra siempre coincide
con el release; no hay que editar código para subir de versión.

Para probar la compilación de releases sin publicar nada (requiere
[GoReleaser](https://goreleaser.com)):

```bash
goreleaser release --snapshot --clean
```
