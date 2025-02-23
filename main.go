package main

import (
    "database/sql"
    "fmt"
    "log"
    "net/http"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
    _ "github.com/mattn/go-sqlite3"
)

type Kunde struct {
    ID               int       `json:"id"`
    Vorname          string    `json:"vorname"`
    Nachname         string    `json:"nachname"`
    Link             string    `json:"link"`
    Beginndatum      time.Time `json:"beginndatum"`
    MonatePlusMinus  int       `json:"monate_plusminus"`
    MAC              string    `json:"mac"`
    Passwort         string    `json:"passwort"`
    Notizen          string    `json:"notizen"`
    Geraet           string    `json:"geraet"`
    Benutzername     string    `json:"benutzername"`
    Passwort2        string    `json:"passwort2"`
    URL              string    `json:"url"`
    WebPortal        string    `json:"web_portal"`
    Ablaufdatum      time.Time `json:"ablaufdatum"`
    GenutzteTage     int       `json:"genutzte_tage"`
    VerbleibendeTage int       `json:"verbleibende_tage"`
}

var db *sql.DB

func main() {
    var err error
    db, err = sql.Open("sqlite3", "./kunden.db")
    if err != nil {
        log.Fatal("Datenbankverbindung fehlgeschlagen:", err)
    }
    defer db.Close()

    initDB()

    gin.SetMode(gin.ReleaseMode)
    r := gin.Default()
    r.LoadHTMLGlob("templates/*")
	r.Use(func(c *gin.Context) {
    c.Writer.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
})
    r.StaticFile("/favicon.ico", "./static/favicon.ico")
    r.SetTrustedProxies(nil)

    r.GET("/", listKunden)
    r.POST("/kunden", createKunde)
    r.PUT("/kunden/:id", updateKunde)
    r.DELETE("/kunden/:id", deleteKunde)
    r.DELETE("/kunden", deleteMultipleKunden)

    fmt.Println("Server läuft auf http://localhost:8080")
    log.Fatal(r.Run(":8080"))
}





func initDB() {
    sqlStmt := `CREATE TABLE IF NOT EXISTS kunden (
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
    );`

    _, err := db.Exec(sqlStmt)
    if err != nil {
        log.Fatal("Fehler beim Tabellen-Erstellen:", err)
    }
}

func listKunden(c *gin.Context) {
    rows, err := db.Query(`
        SELECT 
            id, vorname, nachname, link, 
            COALESCE(beginndatum, '') AS beginndatum,
            monate_plusminus, mac,
            passwort, notizen, geraet, 
            benutzername, passwort2, url, web_portal
        FROM kunden
    `)
    if err != nil {
        c.AbortWithError(http.StatusInternalServerError, err)
        return
    }
    defer rows.Close()

    var kunden []Kunde
    for rows.Next() {
        var k Kunde
        var beginndatumStr string

        err := rows.Scan(
            &k.ID, &k.Vorname, &k.Nachname, &k.Link,
            &beginndatumStr, &k.MonatePlusMinus, &k.MAC,
            &k.Passwort, &k.Notizen, &k.Geraet,
            &k.Benutzername, &k.Passwort2, &k.URL, &k.WebPortal,
        )
        if err != nil {
            c.AbortWithError(http.StatusInternalServerError, err)
            return
        }

        if beginndatumStr != "" {
            k.Beginndatum, err = time.Parse("02.01.2006", beginndatumStr) // Format: dd.MM.yyyy
            if err != nil {
                log.Printf("Fehler beim Parsen des Beginndatums: %v", err)
                k.Beginndatum = time.Time{}
            }
            k.Ablaufdatum = k.Beginndatum.AddDate(0, k.MonatePlusMinus, 0)
            k.GenutzteTage = int(time.Since(k.Beginndatum).Hours() / 24)
            k.VerbleibendeTage = int(k.Ablaufdatum.Sub(time.Now()).Hours() / 24)
        } else {
            k.Beginndatum = time.Time{}
        }

        kunden = append(kunden, k)
    }

    c.HTML(http.StatusOK, "index.html", gin.H{"Kunden": kunden})
}

		type CreateKundeRequest struct {
			Vorname         string `json:"vorname"`
			Nachname        string `json:"nachname"`
			Link            string `json:"link"`
			Beginndatum     string `json:"beginndatum"`
			MonatePlusMinus int    `json:"monate_plusminus"`
			MAC             string `json:"mac"`
			Passwort        string `json:"passwort"`
			Notizen         string `json:"notizen"`
			Geraet          string `json:"geraet"`
			Benutzername    string `json:"benutzername"`
			Passwort2       string `json:"passwort2"`
			URL             string `json:"url"`
			WebPortal       string `json:"web_portal"`
		}

		func createKunde(c *gin.Context) {
			var req CreateKundeRequest
			if err := c.BindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Ungültiges Datenformat"})
				return
			}

			var beginndatum time.Time
			if req.Beginndatum == "" {
				beginndatum = time.Now()
			} else {
				var err error
				beginndatum, err = time.Parse("02.01.2006", req.Beginndatum)
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Datum muss im Format DD.MM.JJJJ sein"})
					return
				}
			}

			res, err := db.Exec(`
				INSERT INTO kunden (
					vorname, nachname, link, beginndatum,
					monate_plusminus, mac, passwort, notizen,
					geraet, benutzername, passwort2, url, web_portal
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				req.Vorname, req.Nachname, req.Link, beginndatum.Format("02.01.2006"),
				req.MonatePlusMinus, req.MAC, req.Passwort, req.Notizen,
				req.Geraet, req.Benutzername, req.Passwort2, req.URL, req.WebPortal,
			)

			if err != nil {
				log.Printf("Datenbankfehler: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Datenbankfehler"})
				return
			}

			id, _ := res.LastInsertId()
			c.JSON(http.StatusCreated, gin.H{"id": id})
		}

		func updateKunde(c *gin.Context) {
			id := c.Param("id")
			
			var updateData map[string]string
			if err := c.BindJSON(&updateData); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Ungültiges Format"})
				return
			}

			// Whitelist der erlaubten Felder
			allowed := map[string]bool{
				"vorname": true, "nachname": true, "link": true,
				"beginndatum": true, "monate_plusminus": true,
				"mac": true, "passwort": true, "notizen": true,
				"geraet": true, "web_portal": true, "benutzername": true,
				"passwort2": true, "url": true,
			}

			tx, _ := db.Begin()
			for field, value := range updateData {
				if !allowed[field] {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Ungültiges Feld: " + field})
					tx.Rollback()
					return
				}

				// Datumsvalidierung
				if field == "beginndatum" {
					_, err := time.Parse("02.01.2006", value)
					if err != nil {
						c.JSON(http.StatusBadRequest, gin.H{"error": "Datum muss DD.MM.JJJJ sein"})
						tx.Rollback()
						return
					}
				}

				_, err := tx.Exec(
					"UPDATE kunden SET "+field+" = ? WHERE id = ?",
					value,
					id,
				)
				if err != nil {
					tx.Rollback()
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Datenbankfehler bei Feld " + field})
					return
				}
			}
			tx.Commit()
			c.JSON(http.StatusOK, gin.H{"status": "Alle Felder aktualisiert"})
		}

func deleteKunde(c *gin.Context) {
    id := c.Param("id")
    _, err := db.Exec("DELETE FROM kunden WHERE id = ?", id)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.Status(http.StatusNoContent)
}

func deleteMultipleKunden(c *gin.Context) {
    var ids []int
    if err := c.BindJSON(&ids); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Ungültige IDs"})
        return
    }

    query := "DELETE FROM kunden WHERE id IN (?" + strings.Repeat(",?", len(ids)-1) + ")"
    params := make([]interface{}, len(ids))
    for i, id := range ids {
        params[i] = id
    }

    _, err := db.Exec(query, params...)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.Status(http.StatusNoContent)
}