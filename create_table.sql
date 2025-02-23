CREATE TABLE kunden (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    vorname TEXT NOT NULL DEFAULT '',
    nachname TEXT NOT NULL DEFAULT '',
    link TEXT NOT NULL DEFAULT '',
    beginndatum TEXT NOT NULL DEFAULT '',
    monate_plusminus INTEGER NOT NULL DEFAULT 0,
    mac TEXT NOT NULL DEFAULT '',
    passwort TEXT NOT NULL DEFAULT '',
    notizen TEXT NOT NULL DEFAULT '',
    geraet TEXT NOT NULL DEFAULT '',
    benutzername TEXT NOT NULL DEFAULT '',
    passwort2 TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    web_portal TEXT NOT NULL DEFAULT ''
);
