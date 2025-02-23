ATTACH DATABASE 'kunden.db.new' AS new;
INSERT INTO new.kunden SELECT 
    id, vorname, nachname, link, 
    beginndatum, monate_plusminus, mac,
    passwort, notizen, 
    geraet,
    benutzername, passwort2, 
    url,
    web_portal
FROM kunden;