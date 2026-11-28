# eagle_aerospace_site

Strona https://eagleaero.space: serwer w Go (stdlib), szablony `html/template`.

- treść: `tmpl/data_pl.go` i `tmpl/data_en.go` (identyczna struktura, pilnuje tego `TestLanguageParity`),
- szablony: `templates/`, style: `content/style.css`; jedyny JS to `content/scripts/nav.js`,
- formularz kontaktowy: `submission/` (zapis do JSONL + wysyłka SMTP).

## Lokalnie

```sh
go run . -host 127.0.0.1 -port 8080 -submissions-file ./submissions.jsonl
go test ./...
```

`go test` celowo nie przechodzi, dopóki w treści jest znacznik `[UZUPEŁNIJ` (`TestNoPlaceholders`).
Ten sam test uruchamia się w CI przed deployem, więc placeholder nie trafi na produkcję.

### Zasady treści

- Każda zmiana w PL i EN jednocześnie.
- W stringach PL po jednoliterowych wyrazach (a, i, o, u, w, z) i po „—” wstawiamy twardą spację ` `
  (sprawdza `TestPolishNoOrphans`).
- Plakietka „Nowe” jest sterowana polem `NewUntil` (data); wygasa sama, bez deployu.

## Deploy

Push na `main` uruchamia `.github/workflows/deploy.yml` (build, vet, test, Ansible). Zmiany idą przez PR.

## Formularz kontaktowy: SMTP (MXroute)

Poczta domeny jest w MXroute (`heracles.mxrouting.net`). Formularz wysyła z i na `biuro@eagleaero.space`,
logując się tym kontem; `Reply-To` to adres osoby z formularza.

- Zgłoszenie najpierw trafia do pliku JSONL, mail idzie w tle. Awaria poczty nie gubi zgłoszenia,
  a błąd jest logowany na poziomie ERROR (`smtp send failed`).
- Szyfrowanie jest wymuszone: port 465 = implicit TLS, 587 = STARTTLS; bez TLS nic nie jest wysyłane.
- Hasło tylko w zmiennej `EAGLE_SMTP_PASS` (flaga `-smtp-pass` działa, ale jest widoczna w `ps`).

### Wdrożenie na serwerze (ręcznie, jednorazowo)

Usługa działa jako jednostka użytkownika `eagle_site` (`systemctl --user`). Jako ten użytkownik:

```sh
# 1. Sprawdź obecną jednostkę i porównaj -host/-port z deploy/systemd/smtp.conf
systemctl --user cat eagle_site.service

# 2. Katalog na zgłoszenia poza releases/ (stare wydania są usuwane razem z zawartością)
install -d -m 700 ~/eagle_site_v2/data
# jeśli istnieje dotychczasowy plik w bieżącym wydaniu, przenieś go:
[ -f ~/eagle_site_v2/current/submissions.jsonl ] && \
  cat ~/eagle_site_v2/current/submissions.jsonl >> ~/eagle_site_v2/data/submissions.jsonl

# 3. Hasło (plik 0600, nigdy w repo)
install -d -m 700 ~/.config/eagle_site
install -m 600 /dev/null ~/.config/eagle_site/smtp.env
$EDITOR ~/.config/eagle_site/smtp.env        # EAGLE_SMTP_PASS=...

# 4. Drop-in
install -d ~/.config/systemd/user/eagle_site.service.d
cp deploy/systemd/smtp.conf ~/.config/systemd/user/eagle_site.service.d/smtp.conf
systemctl --user daemon-reload
systemctl --user restart eagle_site.service

# 5. Sprawdzenie
journalctl --user -u eagle_site.service -n 50 | grep -E 'submission sink ready|smtp'
```

Potem wyślij testowe zgłoszenie z formularza i sprawdź skrzynkę oraz log
(`submission sent via smtp` albo `smtp send failed`).

Alternatywa: w Ansible ustaw `manage_smtp_dropin: true` (rola instaluje wtedy drop-in i tworzy pusty
`smtp.env` z prawami 0600, nie dotykając jego treści). Domyślnie jest `false`.

### Dostarczalność

SPF (`include:mxroute.com -all`) i DKIM (selektor `x`) są ustawione. Brakuje rekordu DMARC; warto dodać
`_dmarc.eagleaero.space TXT "v=DMARC1; p=none; rua=mailto:biuro@eagleaero.space"`.
Jeśli maile z formularza trafią do spamu, dodaj `biuro@eagleaero.space` do białej listy w filtrze MXroute.
