# Видео на втором сервере без публичного адреса хранилища

Состояние — отдельная конфигурация для пробного запуска. Обычная команда `release.sh site` её не включает. Сначала обновите сайт и проверьте рейтинг. Следующие этапы требуют доступа к обоим серверам. Если команда завершилась ошибкой, остановитесь на этом шаге.

## Кто с кем соединяется

```text
Зритель → HTTPS ravshan.tv → Nginx
                             ├─ API, PostgreSQL и старая библиотека на сайте
                             └─ 127.0.0.1:18090 → SSH → media:8090 → uploads + clips (только чтение клипов)

Хранилище → link → исходящий SSH на ravshan.tv
            social → /socket/queue.sock → SSH → 127.0.0.1:18091 → очередь → PostgreSQL
            social → proxy:3128 → HTTPS к TikTok, Instagram и разрешённым CDN
```

На хранилище у Compose нет опубликованных портов. В сети delivery к media подключается link. У social нет пароля БД, ключа SSH и секрета подписания видео. У него есть отдельный ключ очереди, доступ к общему сокету и каталогам скачивания. Proxy ограничивает назначения, но выходит с сетевого адреса сервера или его NAT. Для отличающегося внешнего адреса нужен отдельный исходящий шлюз у провайдера. Уберите публичный IPv6 у гостевой ОС либо обеспечьте аналогичную фильтрацию IPv6.

Плеер видит путь на ravshan.tv и может скопировать ответ. Подписанный билет содержит параметры и срок, адрес хранилища в него не входит. У новых клипов публичные случайные имена на ravshan.tv. Отзыв доступа к уже полученным байтам невозможен. Адрес исходящего SSH виден администратору сервера сайта. Не публикуйте служебные журналы. Защиту от заполнения внешнего канала предоставляет провайдер.

Nginx передаёт поток без записи видео в буфер на диске. Остаются расходы на трафик, TLS и SSH. На машине с одним ядром сначала проверьте одновременное воспроизведение нескольких видео. До теста не объявляйте массовый запуск. Старые ролики продолжают читаться с прежнего тома. Новые ролики RavshTOK сохраняют текущую модерацию, ограничение 90 секунд и настройку срока хранения. Для загрузки файла действуют 200 МиБ, 3 минуты, автоматическая публикация и 30 дней. Сайт выдаёт разрешения, проверяет подтверждения, создаёт публикации, учитывает голоса и блокировки.

## 1. Проверка без изменения Windows

В PowerShell администратора выполните

```powershell
Get-WindowsFeature -Name Hyper-V,Hyper-V-PowerShell | Format-Table Name,InstallState
Get-CimInstance Win32_ComputerSystem | Format-List Manufacturer,Model,HypervisorPresent
Get-CimInstance Win32_Processor | Format-List VirtualizationFirmwareEnabled,SecondLevelAddressTranslationExtensions,VMMonitorModeExtensions
docker info --format 'Docker CPU={{.NCPU}} RAM={{.MemTotal}}'
```

Не останавливайте bbox-receiver. Docker Desktop на Windows Server 2022 [официально не поддерживается](https://docs.docker.com/desktop/setup/install/windows-install/). Для постоянной работы подготовьте на этом хосте Linux VM с Docker Engine, Compose, Git и отдельным диском. Начальный ориентир — 4 vCPU, 6–8 ГиБ RAM, диск под медиа с запасом места для ОС и временных файлов. Для виртуального сервера уточните [поддержку вложенной виртуализации](https://learn.microsoft.com/en-us/windows-server/virtualization/hyper-v/enable-nested-virtualization). Работающий WSL сам по себе не подтверждает доступность создания такой VM. Не включайте Hyper-V и не перезапускайте Windows в рамках диагностики.

На сервере сайта проверьте локальные привязки и синтаксис. До настройки оба новых порта должны быть свободны. Не присылайте целиком конфигурацию Nginx.

```bash
cd /opt/ravshpred
df -h /
ss -lnt '( sport = :18090 or sport = :18091 )'
nginx -t
sshd -t
git rev-parse HEAD
```

## 2. Подготовка гостевой Linux на хранилище

Команды дальше выполняются от root в Bash. Гостю достаточно исходящего соединения. Не назначайте ему публичный адрес, не пробрасывайте порты. Работайте через консоль виртуальной машины. Проверьте, что /srv/ravshan-media действительно указывает на отдельный диск. Не используйте существующие каталоги с чужими файлами. Получите доступ к приватному Git через отдельный ключ только для чтения.

```bash
git clone --branch master https://github.com/rafchibuz/ravshpred.git /opt/ravshpred-media
cd /opt/ravshpred-media
git rev-parse HEAD
docker compose version
mountpoint -q /srv/ravshan-media && df -h /srv/ravshan-media
```

Сверьте коммиты с сайтом. Только после проверки точки монтирования создайте каталоги и ключ при первой установке.

```bash
umask 077
mountpoint -q /srv/ravshan-media && install -d -o 10001 -g 10001 -m 750 /srv/ravshan-media/{uploads,social,social/ravshtok,work}
install -d -o 10001 -g 10001 -m 700 /etc/ravshan-link
test ! -e /etc/ravshan-link/id_ed25519 && ssh-keygen -q -t ed25519 -N '' -f /etc/ravshan-link/id_ed25519
chown 10001:10001 /etc/ravshan-link/id_ed25519
cat /etc/ravshan-link/id_ed25519.pub
test -e .env.private || install -m 600 deploy/private.env.example .env.private
```

Только строка из файла **.pub** нужна для authorized_keys на сайте. Закрытый ключ остаётся на гостевой ОС. Сгенерируйте в менеджере паролей два независимых значения по 64 случайных шестнадцатеричных символа. В редакторе задайте MEDIA_SECRET и RAVSHTOK_QUEUE_KEY в .env.private. На сайте внесите те же два значения в .env без дублей. Если ключ MEDIA_SECRET уже используется, сохраните его. Проверьте SITE_SSH_PORT. Не отправляйте ключи в чат. Конфигурация предполагает, что ravshan.tv указывает прямо на сервер сайта и порт SSH доступен гостевой ОС.

## 3. Ограниченная учётная запись на сайте

Пример для Debian/Ubuntu с OpenSSH. Оставьте существующую административную сессию открытой. Используйте нового пользователя без sudo и доступа к Docker. Для уже существующей учётной записи сначала проверьте её назначение.

```bash
cd /opt/ravshpred
useradd --create-home --shell /usr/sbin/nologin rav-media
install -d -o rav-media -g rav-media -m 700 /home/rav-media/.ssh
test ! -e /home/rav-media/.ssh/authorized_keys && install -o rav-media -g rav-media -m 600 /dev/null /home/rav-media/.ssh/authorized_keys
nano /home/rav-media/.ssh/authorized_keys
awk '{print "ravshan-front", $1, $2}' /etc/ssh/ssh_host_ed25519_key.pub
```

В authorized_keys нужна ровно одна строка с публичным ключом хранилища и ограничениями перед ним

```text
restrict,port-forwarding,permitlisten="127.0.0.1:18090",permitopen="127.0.0.1:18091" ssh-ed25519 ВАШ_ПУБЛИЧНЫЙ_КЛЮЧ
```

Строку ravshan-front из вывода awk по доверенному каналу внесите в **/etc/ravshan-link/known_hosts на гостевой Linux**. Выполните там `chown 10001:10001 /etc/ravshan-link/known_hosts`. Не отключайте проверку ключа хоста.

На сайте после просмотра действующих Match-секций сохраните резервную копию sshd_config. Добавьте содержимое deploy/private/sshd.conf в конец sshd_config один раз, с учётом правил AllowUsers и групп. Проверьте фактически применяемые ограничения до перезагрузки конфигурации.

```bash
cp -p /etc/ssh/sshd_config "/root/sshd_config.before-media-$(date +%s)"
nano /etc/ssh/sshd_config
sshd -t && sshd -T -C user=rav-media,host=localhost,addr=127.0.0.1 | grep -E '^(gatewayports|permitlisten|permitopen|maxsessions|allowtcpforwarding|authenticationmethods) '
```

Ожидаются gatewayports no, maxsessions 0, authenticationmethods publickey и только два указанных направления. Если всё правильно, выполните `sshd -t && systemctl reload ssh` и проверьте обычный административный вход во второй сессии. [Документация OpenSSH](https://man.openbsd.org/sshd_config).

## 4. Сначала проверить путь к хранилищу

Команды гостевой Linux

```bash
cd /opt/ravshpred-media
storage() { docker compose --env-file .env.private -f deploy/compose.private.yaml "$@"; }
storage config --quiet
storage build media link proxy social
storage run --rm --no-deps --entrypoint squid proxy -k parse -f /etc/squid/squid.conf
mountpoint -q /srv/ravshan-media && storage up -d media link proxy
storage ps
```

Ожидаются healthy для media, запущенные link и proxy, пустой список опубликованных портов. На сайте проверьте, что слушатель только на 127.0.0.1, затем выполните локальный запрос.

```bash
ss -lnt '( sport = :18090 )'
curl -fsS --max-time 5 http://127.0.0.1:18090/health
```

Сохраните копию действующего HTTPS-вхоста. Скопируйте limits.conf в каталог, включённый один раз на уровне http. Для Debian с действующим include /etc/nginx/conf.d/*.conf подойдут команды

```bash
cd /opt/ravshpred
install -d /etc/nginx/snippets
install -m 644 deploy/private/limits.conf /etc/nginx/conf.d/rav-video-limits.conf
install -m 644 deploy/private/video.conf /etc/nginx/snippets/rav-video.conf
```

Внутри существующего HTTPS-блока **только ravshan.tv** перед общими регулярными location добавьте `include /etc/nginx/snippets/rav-video.conf;`. Не включайте его для default_server и других доменов. Убедитесь, что `^~` для /media/ или /video-storage/ не перекрывает новые пути. Сохраните проверки Host и SNI. [Настройки потоковой передачи Nginx](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_request_buffering).

```bash
nginx -t && systemctl reload nginx
bash deploy/scripts/release.sh check
```

Нужен ответ **media check passed**. До этого момента загрузку не включайте.

## 5. Отдельно переключить RavshTOK

Проверьте свободное место перед сборкой. Если места мало, не запускайте сборку воркера. Не удаляйте том с прежними видео. Дождитесь окончания обработки старых заявок. На сайте в .env задайте RAVSHTOK_MODE=queue и убедитесь, что есть ровно один RAVSHTOK_QUEUE_KEY. Для полного обновления стека впредь используйте оба файла Compose.

```bash
cd /opt/ravshpred
sitequeue() { docker compose --env-file .env -f deploy/compose.yaml -f deploy/compose.queue.yaml "$@"; }
sitequeue config --quiet
sitequeue build ravshtok-worker
sitequeue up -d --no-deps --no-build ravshtok-worker
sitequeue port ravshtok-worker 8091
```

Ожидается 127.0.0.1:18091. На гостевой Linux сначала проверьте сокет и авторизацию без захвата заданий.

```bash
storage run --rm --no-deps --entrypoint python social -c 'import remote; print("queue OK", isinstance(remote.request("/known"), list))'
```

Если проверка вернула True, выполните `storage up -d social`. Проверьте `storage ps` и `storage logs --tail 20 social` локально. Отправьте по одному своему общедоступному ролику TikTok и Instagram, пройдите обычную модерацию. Проверьте открытие, перемотку, короткую ссылку, удаление и проигрывание старых видео. Сторонние сервисы могут требовать вход, ограничивать скачивание или использовать другой CDN. Не разрешайте произвольные адреса ради одного ролика.

## 6. Включение файлов и откат

На сайте убедитесь, что в .env есть одна строка MEDIA_ENABLED=false. Для запуска по готовности выполните

```bash
cd /opt/ravshpred
bash deploy/scripts/release.sh enable
curl -fsS https://ravshan.tv/health/ready
```

Проверьте маленький собственный MP4 и просмотр в другом браузере. В инструментах разработчика у видео должен быть только origin https://ravshan.tv. Не отправляйте HAR и подписанные ссылки в чат. Убедитесь, что в административном разделе видны автор и блокировка, а при недоступном туннеле нет перенаправления на альтернативный адрес.

Для отключения файлов выполните `bash deploy/scripts/release.sh disable`. Для возврата локального скачивания остановите social на госте, задайте RAVSHTOK_MODE=local на сайте и пересоздайте только ravshtok-worker командой `docker compose --env-file .env -f deploy/compose.yaml up -d --no-deps --no-build ravshtok-worker`. В этом режиме ещё не завершённые задания возвращаются после истечения аренды. Оставьте media, link и Nginx для воспроизведения новых роликов. Пока social выключен, очистка удалённых клипов v2 приостановлена. Не удаляйте каталог данных или Docker volumes. Перед очередным `release.sh site` отключите загрузку файлов через disable, после обновления повторите check и enable.
