# OneCloudRiver — Manual de Uso

Sistema de archivos nativo para OneDrive en Linux.

OneCloudRiver monta tu OneDrive como un sistema de archivos FUSE en Linux,
permitiendo leer, escribir, crear y borrar archivos directamente desde el
explorador de archivos (Nautilus, Dolphin, Thunar, etc.) y la terminal.

---

## Instalación

### Desde el binario (zip)

```bash
unzip onecloudriver_linux_amd64.zip
sudo cp onecloudriver /usr/local/bin/
```

### Desde el paquete .deb

```bash
sudo dpkg -i onecloudriver_*.deb
```


### Desde el paquete .rpm

```bash
sudo dnf install ./onecloudriver*.rpm
```

O con el gestor de paquetes de tu distro (requiere `fuse3`, que se resuelve automáticamente):

```bash
# Fedora / RHEL 8+ / Rocky Linux / AlmaLinux
sudo dnf install ./onecloudriver-0.1.4-1.x86_64.rpm

# RHEL / CentOS 7 (antiguos)
sudo yum install ./onecloudriver-0.1.4-1.x86_64.rpm

# openSUSE
sudo zypper install ./onecloudriver-0.1.4-1.x86_64.rpm
```

El paquete instala el binario en `/usr/local/bin`, la página de manual (`man onecloudriver`),
la plantilla de servicio systemd y la documentación en `/usr/share/doc/onecloudriver/`.

### Desde el paquete de Arch (.pkg.tar.zst)

Para Arch Linux y sus derivados (CachyOS, Manjaro, EndeavourOS, ...):

```bash
sudo pacman -U ./onecloudriver-0.1.4-1-x86_64.pkg.tar.zst
```

`fuse3` se resuelve automáticamente desde los repositorios oficiales. El paquete
incluye además las dos páginas de manual, la licencia en
`/usr/share/licenses/onecloudriver/` y la misma unit de systemd de usuario que el
`.deb`/`.rpm`.

### Requisitos

- **FUSE**: `sudo apt install fuse3` (o `fuse` en distribuciones antiguas)
- **Permisos**: el usuario debe pertenecer al grupo `fuse`
  ```bash
  sudo usermod -aG fuse $USER
  # Cerrar sesión y volver a entrar
  ```

---

## Configuración inicial

### 1. Añadir una cuenta de Microsoft

```bash
onecloudriver account add
```

Esto abre el navegador en `http://localhost:9090/callback`. Inicia sesión con tu
cuenta de Microsoft y autoriza a OneCloudRiver a acceder a tus archivos.

Si el navegador no está disponible, el programa muestra una URL para copiar y
pegar manualmente.

### 2. Listar cuentas configuradas

```bash
onecloudriver account list
```

### 3. Eliminar una cuenta

```bash
# Pregunta si borrar la caché local
onecloudriver account remove usuario@outlook.com

# Borrar cuenta y caché sin preguntar
onecloudriver account remove usuario@outlook.com --purge

# Conservar la caché local
onecloudriver account remove usuario@outlook.com --keep
```

---

## Registro (logging)

Los registros operativos se escriben en formato JSON en
`~/.config/onecloudriver/onecloudriver.log`. El nivel mínimo predeterminado es
**Info**, por lo que los registros `Trace` y `Debug` no se guardan durante el uso
normal.

El nivel se puede configurar con el flag global `--log-level`:

```bash
# Más detalle para diagnosticar problemas
onecloudriver --log-level debug mount ~/OneDrive -a usuario@outlook.com

# Máxima verbosidad
onecloudriver --log-level trace mount ~/OneDrive -a usuario@outlook.com
```

Los niveles admitidos son `trace`, `debug`, `info`, `warn` y `error`. El valor
predeterminado es `info` y se aplica solo a esa ejecución; no modifica la
configuración de la cuenta.

---

## Idioma

La CLI detecta automáticamente el idioma de salida a partir del locale del
sistema (`LC_ALL`, `LC_MESSAGES`, `LANG`), con inglés como respaldo cuando el
idioma no está soportado. Los idiomas soportados son inglés (`en`) y español
(`es`).

Puedes sobrescribir el idioma con el flag global `--lang`:

```bash
# Forzar español
onecloudriver --lang es list -a usuario@outlook.com

# Forzar inglés
onecloudriver --lang en list -a usuario@outlook.com
```

Solo se traduce la salida orientada al usuario (ayuda, tablas, mensajes de
progreso/estado). La salida para máquinas (`--output json|yaml`), los archivos
de registro y el contexto de los errores se mantienen en inglés.

---

## Montar OneDrive

### Montaje básico

```bash
onecloudriver mount /ruta/al/mountpoint -a usuario@outlook.com
```

Ejemplo:

```bash
mkdir ~/OneDrive
onecloudriver mount ~/OneDrive -a usuario@outlook.com
```

### Flags de configuración de caché

| Flag | Default | Descripción |
|---|---|---|
| `--cache-dir` | `~/.cache/onecloudriver/<cuenta>` | Directorio raíz para la caché — **solo sesión, nunca se guarda en la config de la cuenta** |
| `--cache-ttl` | `60s` | TTL de metadatos (ej: `5m`, `300s`) |
| `--cache-max-entries` | `2000` | Máximo de carpetas con hijos cacheados |
| `--cache-max-size` | `0` (sin límite) | Tamaño máximo de caché de contenido (ej: `1GB`, `500MB`) |

### Desmontaje

Presiona `Ctrl+C` en la terminal donde ejecutaste `mount`. Si el explorador de
archivos está abierto en el mountpoint, el desmontaje usa lazy-unmount y se
completa cuando cierres el explorador.

### Configuración persistida

Al montar con éxito, la configuración se guarda automáticamente en
`~/.config/onecloudriver/<cuenta>.json` y se reutiliza en la siguiente sesión.
Esto incluye el punto de montaje, los parámetros de caché, y las opciones
avanzadas.

**Excepción:** `--cache-dir` es un override solo de sesión y **nunca** se guarda, para que una ruta temporal (p. ej. `/tmp/...`) no pueda sobrescribir el directorio de caché configurado para futuros mounts.

El JSON de cuenta queda así:

```json
{
  "name": "usuario@outlook.com",
  "config": { "...oauth2..." },
  "expires_at": 1785884980,
  "mount": {
    "defaultMountpoint": "/home/usuario/OneDrive",
    "cacheDir": "~/.cache/onecloudriver/usuario@outlook.com",
    "cacheTTL": "60s",
    "cacheMaxEntries": 2000,
    "cacheMaxSize": 0,
    "deltaInterval": "5m",
    "maxUploadsInFlight": 5,
    "maxUploadRetries": 5,
    "httpTimeout": "15s",
    "graphRetries": 3
  }
}
```

Los campos que no aparezcan en el JSON usan sus valores por defecto.

#### Tabla completa de parámetros

| Campo JSON | Flag CLI | Default | Descripción |
|---|---|---|---|
| `defaultMountpoint` | *(argumento posicional)* | `./<cuenta>` | Último punto de montaje usado con éxito |
| `cacheDir` | `--cache-dir` | `~/.cache/onecloudriver/<cuenta>` | Directorio raíz de la caché (un valor de sesión de `--cache-dir` nunca se guarda) |
| `cacheTTL` | `--cache-ttl` | `60s` | TTL base de metadatos cacheados |
| `cacheMaxEntries` | `--cache-max-entries` | `2000` | Máximo de carpetas con hijos cacheados |
| `cacheMaxSize` | `--cache-max-size` | `0` (sin límite) | Tamaño máximo de ContentCache en disco |
| `deltaInterval` | `--delta-interval` | `5m` | Intervalo de polling del endpoint `/delta` |
| `maxUploadsInFlight` | `--max-uploads` | `5` | Subidas simultáneas máximas |
| `maxUploadRetries` | `--upload-retries` | `5` | Reintentos antes de abandonar una subida |
| `httpTimeout` | `--http-timeout` | `15s` | Timeout de peticiones HTTP a Graph |
| `graphRetries` | `--graph-retries` | `3` | Reintentos HTTP en errores 429/503 |
| `preWarmDepth` | `--pre-warm-depth` | `2` | Profundidad de prefetch de metadatos (0=off) |

Los parámetros avanzados (`deltaInterval`, `maxUploadsInFlight`, etc.) no se
escriben en el JSON a menos que el usuario los configure explícitamente con los
flags CLI. Si no están en el JSON, se usan los defaults.

#### Ejemplo: personalizar y persistir

```bash
# Primer montaje: configura todo
onecloudriver mount ~/OneDrive -a user@outlook.com \
    --cache-ttl 120s \
    --cache-max-size 2GB \
    --delta-interval 10m \
    --max-uploads 3

# Siguientes montajes: hereda la configuración automáticamente
onecloudriver mount
# → Usando punto de montaje guardado: /home/usuario/OneDrive
# → (cache-ttl=120s, cache-max-size=2GB, delta-interval=10m, max-uploads=3)
```

### Pre-warm (caché de metadatos)

Después del montaje, la caché de metadatos comienza vacía: el primer acceso a
una subcarpeta dispara una petición HTTP para obtener la estructura de la
carpeta. **Pre-warm** prefetcha la estructura de carpetas (solo metadatos, nunca
contenido) hasta N niveles de profundidad mediante BFS, para que el primer
acceso a las carpetas prefetchadas se complete desde caché con latencia mínima.

#### Configuración

| Campo JSON | Flag CLI | Default | Rango | Descripción |
|---|---|---|---|---|
| `preWarmDepth` | `--pre-warm-depth` | `2` | `0–10` | Niveles de metadatos a prefetchear tras el montaje. `0` desactiva. |

#### Ejemplos

```bash
# Default: prefetcha 2 niveles (root + hijos inmediatos)
onecloudriver mount ~/OneDrive -a usuario@outlook.com

# Desactiva pre-warm
onecloudriver mount ~/OneDrive -a usuario@outlook.com --pre-warm-depth 0

# Prefetch agresivo (3 niveles)
onecloudriver mount ~/OneDrive -a usuario@outlook.com --pre-warm-depth 3

# Personalizado: guarda para futuros montajes
onecloudriver mount ~/OneDrive -a usuario@outlook.com --pre-warm-depth 1
# → Guardado en config de cuenta; siguiente montaje usa --pre-warm-depth 1
```

**Nota:** Pre-warm es asíncrono y no bloquea el montaje. Se ejecuta con un timeout
de 30 segundos para prevenir un recorrido sin límites de árboles muy grandes. Si el
árbol es muy grande, algunas carpetas más allá del timeout pueden no prefetchearse;
el acceso regular las cacheará bajo demanda.

### Conflictos de sincronización (edición simultánea)

Cuando un archivo se modifica a la vez en local y en remoto, onecloudriver
detecta el conflicto y aplica una política de **"local gana, sin perder
datos"**:

1. Las subidas de un archivo existente llevan el último `ETag` conocido en una
   cabecera `If-Match` (control de concurrencia optimista).
2. Si el servidor responde `412 Precondition Failed` (el elemento remoto cambió
   desde que se leyó ese ETag), gana la versión local.
3. Para no descartar en silencio la edición remota, el elemento remoto se
   renombra primero a `<nombre>_conflict_<fecha>` (p. ej.
   `report_conflict_2026-08-16_15-04-05.md`) en la misma carpeta, y después se
   sube el contenido local con el nombre original.

Ambas versiones permanecen en la carpeta: el archivo con el nombre original
contiene tus ediciones locales, y la copia `_conflict_` conserva la versión
remota para que ningún trabajo se pierda.

---

## Servicio systemd (automontaje)

OneCloudRiver puede instalarse como un servicio systemd de usuario para
montar automáticamente OneDrive al iniciar sesión.

### Instalar el servicio

El mountpoint se determina automáticamente cuando la cuenta tiene un
`defaultMountpoint` guardado que contiene el marcador de instancia `%i`. Una
ruta concreta guardada por el comando interactivo `mount` se ignora con un
aviso, porque reutilizarla en la plantilla compartida haría colisionar varias
cuentas. En los demás casos, `~/OneDrive/%i` se expande a la ruta absoluta del
home (p. ej. `/home/usuario/OneDrive/%i`) como fallback. Puedes sobrescribirlo
con `--mountpoint`:

```bash
# Usa el template guardado si contiene %i;
# las rutas concretas se ignoran con un aviso
onecloudriver service install

# O especifica uno explícito (un ~/ inicial se expande a la ruta del home)
onecloudriver service install --mountpoint /home/usuario/OneDrive/%i
```

Si solo hay **una cuenta** configurada, se usa automáticamente. Con múltiples
cuentas, especifica `--account`:

```bash
onecloudriver service install --mountpoint /home/usuario/OneDrive/%i -a usuario@outlook.com
```

Esto crea la plantilla `~/.config/systemd/user/onecloudriver@.service` y
recarga systemd. Si el directorio del mountpoint no existe, se crea
automáticamente durante la instalación (el CLI lo informa).

### Activar y arrancar en un solo paso

Con `--enable`, el servicio se activa e inicia inmediatamente:

```bash
onecloudriver service install --mountpoint /home/usuario/OneDrive/%i --enable
```

OneDrive se monta en `/home/usuario/OneDrive/usuario@outlook.com` y se
rearranca automáticamente al iniciar sesión.

### Instalar para todas las cuentas

Con `--all`, se instala el servicio para **todas** las cuentas configuradas:

```bash
onecloudriver service install --mountpoint /home/usuario/OneDrive/%i --all --enable
```

### Gestionar el servicio

```bash
# Listar todas las instancias instaladas, incluidas detenidas/deshabilitadas
onecloudriver service list

# Ver el estado de las cuentas actualmente activas
onecloudriver service status

# Ver el estado de una cuenta específica (incluye el journal si falla)
onecloudriver service status usuario@outlook.com

# Iniciar manualmente
onecloudriver service start usuario@outlook.com

# Detener y desmontar (ejecuta fusermount3 -uz + systemctl stop)
onecloudriver service stop usuario@outlook.com

# Ver logs
journalctl --user -u onecloudriver@usuario@outlook.com -f
```

`service list` muestra todas las unidades de usuario instaladas, incluidas las
deshabilitadas, detenidas o nunca iniciadas. Muestra la cuenta, estado de
habilitación, estado activo, subestado y mountpoint.

La consulta de una cuenta muestra el estado normalizado, subestado, PID y
mountpoint. Si la unidad está fallida, detenida o reiniciándose, también muestra
las últimas 10 líneas del journal. Una unidad fallida consultada correctamente
termina con código 0; solo los errores al consultar systemd producen un fallo.

### Salida legible por máquinas

Todos los subcomandos de `service` aceptan `--output` (`-o`) con uno de estos
valores: `text` (por defecto), `json` o `yaml`:

```bash
# Listar instancias instaladas como JSON (JSON válido, solo en stdout)
onecloudriver service list --output json

# Estado de una cuenta como YAML
onecloudriver service status usuario@outlook.com --output yaml

# Resultado de una acción como JSON
onecloudriver service start usuario@outlook.com -o json
```

En los modos `json`/`yaml`, stdout contiene **exactamente un** documento
serializado y ningún texto de progreso, símbolo del printer ni salida cruda de
`systemctl`; los diagnósticos y avisos van a stderr.

| Invocación | Resultado estructurado |
|---|---|
| `service list` | una lista de registros de instancia |
| `service status` | una lista de registros de instancia (misma fuente que `list`) |
| `service status CUENTA` | un objeto de estado (estado, subestado, PID, mountpoint, cola del journal) |
| `install` / `uninstall` / `start` / `stop` | un objeto de resultado de acción (`action`, `ok`, cuentas afectadas, ...) |

Una unidad fallida consultada correctamente sigue saliendo con código 0 y
reporta su estado en el documento. Un formato desconocido se rechaza antes de
cualquier efecto secundario en systemd:

```bash
onecloudriver service list -o xml
# Error: unsupported format: "xml" (valid: text, json, yaml)
```

### Desinstalar el servicio

```bash
# Desinstalar para todas las cuentas (desmonta + stop + disable + borra archivo)
onecloudriver service uninstall --all

# O desinstalar solo las instancias activas actuales
onecloudriver service uninstall
```

### Mountpoint personalizado

```bash
onecloudriver service install --mountpoint /mnt/onedrive/%i
```

### Servicio systemd generado

```ini
[Unit]
Description=OneCloudRiver - OneDrive filesystem for %i
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/onecloudriver mount /home/usuario/OneDrive/%i -a %i
ExecStop=/bin/fusermount3 -uz /home/usuario/OneDrive/%i
Restart=on-failure
RestartSec=10
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=default.target
```

#### Cómo se resuelve la ruta del binario en `ExecStart`

La ruta del binario en `ExecStart` **no** se copia tal cual de cómo invocaste
el comando. `onecloudriver service install` la resuelve así:

1. Si el binario se invocó con una ruta explícita (absoluta o relativa, p. ej.
   `/usr/local/bin/onecloudriver` o `./onecloudriver`), esa ruta se resuelve a
   una ruta absoluta y debe existir y ser ejecutable.
2. En caso contrario (invocado por nombre simple, p. ej. `onecloudriver` desde
   tu `PATH`), se busca con `exec.LookPath`.
3. La ruta de un binario de `go test` (un fichero `*.test` bajo un directorio
   temporal `go-build`) nunca se acepta; en su lugar se usa el nombre canónico
   `onecloudriver`.

Si no se puede resolver ningún binario válido, `service install` falla con un
error y **no escribe la unit**, en lugar de escribir silenciosamente un
`ExecStart` roto. Para el resultado más predecible, ejecuta el comando a través
del binario instalado, p. ej. `/usr/local/bin/onecloudriver service install`.

> ⚠️ **No uses `go run` para `service install`.** `go run` compila en un
> directorio temporal `/tmp/go-build*` y borra el binario al terminar el
> proceso, así que la unit referenciaría una ruta que ya no existe y el
> servicio fallaría con `203/EXEC`. Usa `go build` (o `make build`) y ejecuta
> el binario resultante con una ruta explícita.

#### Solución de problemas: `203/EXEC`

Si una instancia del servicio no arranca con `203/EXEC` en
`systemctl --user status onecloudriver@<cuenta>`, la ruta del binario en
`ExecStart` no existe (p. ej. se generó desde un binario temporal de `go test`
o una ruta obsoleta). Arréglalo reinstalando el servicio con el binario real:

```bash
/usr/local/bin/onecloudriver service uninstall --all
/usr/local/bin/onecloudriver service install -a usuario@outlook.com
systemctl --user daemon-reload
```

### La unit de servicio empaquetada (deb/rpm)

Instalar el paquete `.deb`, `.rpm` o `.pkg.tar.zst` también incluye una plantilla de servicio
systemd **de usuario** en `/usr/lib/systemd/user/onecloudriver@.service`:

```ini
[Unit]
Description=OneCloudRiver - OneDrive Filesystem
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/onecloudriver mount %h/OneDrive/%i -a %i
ExecStop=/bin/fusermount3 -uz %h/OneDrive/%i
Restart=on-failure
RestartSec=10

[Install]
WantedBy=default.target
```

Es una **unit plantilla** (`onecloudriver@.service`): el placeholder `%i` se
sustituye por el nombre de la instancia (la cuenta) al activarla. Por ejemplo,
para automontar la cuenta `usuario@outlook.com` tras instalar el paquete:

```bash
systemctl --user daemon-reload
systemctl --user enable --now 'onecloudriver@usuario@outlook.com.service'
```

- `%i` → el nombre de la cuenta (p. ej. `usuario@outlook.com`)
- `%h` → tu directorio home (p. ej. `/home/usuario`), así que el mountpoint
  por defecto es `$HOME/OneDrive/<cuenta>`

> ⚠️ Solo un `%i`/`%h` **simple** es un specifier. Un `%%` literal en una unit
> es un signo de porcentaje escapado, así que `%%i` se pasaría al comando como
> la cadena literal `%i` y la instancia nunca se expandiría.

Ten en cuenta que `onecloudriver service install` escribe una unit **de nivel
de usuario** en `~/.config/systemd/user/onecloudriver@.service`, que **tiene
precedencia** sobre la empaquetada para tu usuario. Usa `service install` (o
`service uninstall`) cuando quieras la unit generada y consciente de la
cuenta; la unit empaquetada es un fallback que funciona de serie para
cualquier cuenta sin configuración adicional.

---

## Operaciones con archivos

Una vez montado, puedes usar cualquier herramienta estándar de Linux:

```bash
# Listar archivos
ls ~/OneDrive

# Crear carpeta
mkdir ~/OneDrive/NuevaCarpeta

# Crear archivo
echo "Hola mundo" > ~/OneDrive/documento.txt

# Copiar archivos locales a OneDrive
cp foto.jpg ~/OneDrive/Fotos/

# Mover/renombrar
mv ~/OneDrive/documento.txt ~/OneDrive/renombrado.txt

# Borrar
rm ~/OneDrive/archivo_viejo.txt

# Cambiar permisos
chmod 600 ~/OneDrive/secreto.txt

# Actualizar timestamp
touch ~/OneDrive/documento.txt
```

También funciona desde Nautilus, Dolphin, Thunar o cualquier explorador de
archivos que soporte FUSE.

---

## Operaciones CLI (sin montar)

Puedes usar OneCloudRiver directamente desde la línea de comandos sin necesidad
de montar:

### Listar archivos

```bash
onecloudriver list -a usuario@outlook.com
onecloudriver list --path "/Documentos" -a usuario@outlook.com
```

### Subir archivo

```bash
onecloudriver upload archivo_local.txt "/Documentos/" -a usuario@outlook.com
```

### Descargar archivo

```bash
onecloudriver download "/Documentos/archivo.txt" -a usuario@outlook.com
```

### Crear carpeta

```bash
onecloudriver mkdir "/NuevaCarpeta" -a usuario@outlook.com
```

### Copiar

```bash
onecloudriver copy "/origen.txt" "/destino.txt" -a usuario@outlook.com
```

### Mover

```bash
onecloudriver mv "/origen.txt" "/Documentos/" -a usuario@outlook.com
```

### Renombrar

```bash
onecloudriver rename "/viejo.txt" "nuevo.txt" -a usuario@outlook.com
```

### Eliminar

```bash
onecloudriver rm "/archivo.txt" -a usuario@outlook.com
```

### Información

```bash
onecloudriver info "/Documentos/archivo.txt" -a usuario@outlook.com
```

### Sincronizar manualmente

```bash
onecloudriver sync -a usuario@outlook.com
```

Fuerza una sincronización delta inmediata: aplica los cambios remotos
(archivos creados, modificados o borrados desde otros clientes) a la caché
persistida de la cuenta en ese momento y muestra cuántos cambios se han
aplicado, sin esperar al intervalo del poll en segundo plano del mount
(5 minutos por defecto).

Funciona sin necesidad de montar. Un mount en ejecución ya hace su propio poll
en segundo plano y mantiene un bloqueo exclusivo sobre la caché de la cuenta,
así que ejecuta `sync` con la cuenta sin montar (o para el mount/servicio
primero); si no, el comando falla con un mensaje claro.

---

## Modo offline

Si no hay conexión a Internet al montar, OneCloudRiver inicia en modo offline:
solo lectura de los archivos previamente cacheados.

```bash
# Al montar sin red:
⚠️  Sin conexión a Internet. Iniciando en modo offline (solo lectura de caché).
```

Los archivos que ya estaban en la caché se pueden leer. Las operaciones de
escritura no están disponibles en modo offline.

---

## Health check

Al montar, OneCloudRiver verifica que el token de autenticación sea válido
llamando a Microsoft Graph. Si el token expiró o fue revocado:

```
Error: falló la verificación del token contra Microsoft Graph

📋 Diagnóstico: el token de acceso para 'usuario@outlook.com' no es válido.
   Causas comunes:
   • La sesión expiró y el refresh token fue revocado
   • La cuenta fue eliminada o la contraseña cambiada
   • La aplicación fue revocada en el portal de Azure

   Solución: vuelve a autenticarte con:
     onecloudriver account remove usuario@outlook.com
     onecloudriver account add
```

---

## Estructura de la caché

```
~/.cache/onecloudriver/
└── usuario@outlook.com/
    ├── inodes.db          # Metadatos (BoltDB)
    ├── content/           # Archivos cacheados en disco
    │   ├── <id_item_1>
    │   ├── <id_item_2>
    │   └── ...
    └── control.sock       # Socket Unix para el canal de control local (HTTP/JSON)
```

### Canal de control local

OneCloudRiver expone un **canal de control local** mediante un socket Unix (`control.sock`) dentro del directorio de caché de cada cuenta. Este socket permite consultar el estado del proceso montado y, en el futuro, operar sobre él (forzar sincronización, refrescar caché, etc.).

El socket usa **HTTP/JSON** sobre transporte Unix y está restringido por permisos de archivo: solo el mismo usuario que ejecutó el mount puede acceder.

#### Consultar información del daemon

```bash
# Con curl
curl --unix-socket ~/.cache/onecloudriver/usuario@outlook.com/control.sock http://localhost/v1/info

# Respuesta JSON de ejemplo:
{
  "api": {"name": "onecloudriver-control", "version": 1},
  "daemon": {"pid": 12345, "startedAt": "2026-09-05T10:00:00Z", "goVersion": "go1.26.7"},
  "account": {"name": "usuario@outlook.com"},
  "mount": {"state": "running", "mountpoint": "/home/usuario/OneDrive", "cacheDir": "/home/usuario/.cache/onecloudriver/usuario@outlook.com"},
  "config": {"cacheTTL": "60s", "cacheMaxEntries": 2000, "deltaInterval": "5m0s", "maxUploadsInFlight": 5}
}
```

El canal de control está activado por defecto. Pasa `--control-socket off` a `mount` para desactivarlo, o `--control-socket /ruta/al.sock` para colocar el socket en otro sitio (el override es solo de sesión, como `--cache-dir`):

```bash
onecloudriver mount --control-socket off ~/OneDrive/usuario@outlook.com -a usuario@outlook.com
```

La referencia completa del protocolo (endpoints, esquema, ejemplos y ciclo de
vida del socket) está documentada en [`docs/SOCKET-API.md`](SOCKET-API.md).

---

## Auditoría de seguridad

```bash
make security-audit
cat audit-report.txt
```

Herramientas ejecutadas: gosec, govulncheck, golangci-lint, go test -race.

---

## Solución de problemas

### "Device or resource busy" al desmontar

Cierra el explorador de archivos y cualquier terminal con `cd` dentro del
mountpoint. Luego:

```bash
fusermount3 -u /ruta/al/mountpoint
```

### "Transport endpoint is not connected"

El proceso de OneCloudRiver terminó inesperadamente. Desmonta y vuelve a montar:

```bash
fusermount3 -uz /ruta/al/mountpoint
onecloudriver mount /ruta/al/mountpoint -a usuario@outlook.com
```

### El token expiró

```bash
onecloudriver account remove usuario@outlook.com
onecloudriver account add
```

### Permiso denegado (FUSE)

```bash
sudo usermod -aG fuse $USER
# Cerrar sesión y volver a entrar
```

---

## Licencia

OneCloudRiver es software libre.
