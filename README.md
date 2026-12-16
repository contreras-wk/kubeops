# kubeops

Interfaz de terminal para revisar deployments de Kubernetes, hecha en Go con
[Bubble Tea](https://github.com/charmbracelet/bubbletea).

## Qué hace

- Cambia de context y namespace, con búsqueda.
- Muestra la información del cluster y el estado y consumo de sus nodos.
- Lista Deployments, StatefulSets, DaemonSets y CronJobs en recuadros separados, con su estado y búsqueda, y muestra sus recursos asociados, con un diagrama.
- Pods: logs en vivo y del contenedor anterior (pausa, ajuste de línea, descarga), shell y consumo de CPU y memoria.
- Eventos, pods y métricas con refresco cada 5 segundos.
- Port-forward a pods, con varios túneles abiertos a la vez.
- ConfigMaps y Secrets, con filtro por llave. Los valores de los secrets aparecen ocultos.

## Requisitos

- Go 1.26.5 o superior.
- Un kubeconfig (`KUBECONFIG` o `~/.kube/config`).
- `kubectl`, para abrir un shell en un pod.
- `metrics-server` en el cluster, para la pestaña Top.

## Ejecutar

```bash
go run .
```

## Estructura

```
main.go          arranca la aplicación
internal/kube    consultas a Kubernetes; no depende de la interfaz de usuario
internal/tui     pantallas y componentes de Bubble Tea
```

## Pruebas

```bash
go test ./...
```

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
| `ctrl+c` | salir |
