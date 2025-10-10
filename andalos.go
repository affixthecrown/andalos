package main

import (
	"database/sql"
	"log"
	"runtime"

	"github.com/gotk3/gotk3/gdk"
	"github.com/gotk3/gotk3/gtk"
	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func chkit(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func addContent(kind, record string) {
	const q = "INSERT INTO content (`kind`, `record`) VALUES (?, ?)"
	_, err := db.Exec(q, kind, record)
	chkit(err)
}

func main() {
	runtime.LockOSThread() // GTK must live on the main OS thread

	// ---- DB ----
	dsn := "brent:re4egusp@tcp(127.0.0.1:3306)/oldtown?parseTime=true&timeout=3s&readTimeout=3s&writeTimeout=3s"
	var err error
	db, err = sql.Open("mysql", dsn)
	chkit(err)
	chkit(db.Ping())
	defer db.Close()

	// ---- GTK ----
	gtk.Init(nil)

	win, err := gtk.WindowNew(gtk.WINDOW_TOPLEVEL)
	chkit(err)
	win.SetTitle("Add Content")
	win.SetDefaultSize(720, 260)
	win.Connect("destroy", func() { gtk.MainQuit() })

	vbox, err := gtk.BoxNew(gtk.ORIENTATION_VERTICAL, 10)
	chkit(err)
	vbox.SetBorderWidth(10)
	win.Add(vbox)

	// Entry for "record"
	entry, err := gtk.EntryNew()
	chkit(err)
	entry.SetPlaceholderText("Type record text here…")
	vbox.PackStart(entry, false, false, 0)

	// ----- KIND CHOICES (RADIO BUTTONS) -----
	rbDIS, _ := gtk.RadioButtonNewWithLabel(nil, "DIS")
	rbMOV, _ := gtk.RadioButtonNewWithLabelFromWidget(rbDIS, "MOV")
	rbINS, _ := gtk.RadioButtonNewWithLabelFromWidget(rbDIS, "INS")
	rbFEE, _ := gtk.RadioButtonNewWithLabelFromWidget(rbDIS, "FEE")
	rbPOW, _ := gtk.RadioButtonNewWithLabelFromWidget(rbDIS, "POW")

	kinds := []*gtk.RadioButton{rbDIS, rbMOV, rbINS, rbFEE, rbPOW}
	codeFor := map[*gtk.RadioButton]string{
		rbDIS: "DIS",
		rbMOV: "MOV",
		rbINS: "INS",
		rbFEE: "FEE",
		rbPOW: "POW",
	}

	kbox, _ := gtk.BoxNew(gtk.ORIENTATION_HORIZONTAL, 18)
	for _, rb := range kinds {
		kbox.PackStart(rb, false, false, 0)
	}
	vbox.PackStart(kbox, false, false, 0)

	// Add button
	addBtn, _ := gtk.ButtonNewWithLabel("Add")
	vbox.PackStart(addBtn, false, false, 0)

	// Helper: get selected kind code
	getSelectedKind := func() (string, bool) {
		for _, rb := range kinds {
			if rb.GetActive() {
				return codeFor[rb], true
			}
		}
		return "", false
	}

	// Submit handler
	send := func() {
		record, err := entry.GetText()
		chkit(err)

		kind, ok := getSelectedKind()
		if !ok {
			dlg := gtk.MessageDialogNew(win, gtk.DIALOG_MODAL, gtk.MESSAGE_WARNING, gtk.BUTTONS_OK, "Select a kind (DIS/MOV/INS/FEE/POW).")
			dlg.Run()
			dlg.Destroy()
			return
		}
		if record == "" {
			dlg := gtk.MessageDialogNew(win, gtk.DIALOG_MODAL, gtk.MESSAGE_WARNING, gtk.BUTTONS_OK, "Record text cannot be empty.")
			dlg.Run()
			dlg.Destroy()
			return
		}

		addContent(kind, record)
		gtk.MainQuit()

		/*// Reset UI
		entry.SetText("")
		// Clear selection (optional). Remove these lines if you prefer to keep the last selection.
		for _, rb := range kinds {
			rb.SetActive(false)
		}*/
	}

	addBtn.Connect("clicked", send)

	// ---- Key handling: Enter submits; Ctrl+D/M/I/F/P selects kind ----
	handleKey := func(keyVal uint, state uint) bool {
		// Enter submits
		if keyVal == gdk.KEY_Return || keyVal == gdk.KEY_KP_Enter {
			send()
			return true
		}

		// Ctrl+<letter> selects respective kind
		if state&uint(gdk.CONTROL_MASK) != 0 {
			switch keyVal {
			case gdk.KEY_d, gdk.KEY_D:
				rbDIS.SetActive(true)
				return true
			case gdk.KEY_m, gdk.KEY_M:
				rbMOV.SetActive(true)
				return true
			case gdk.KEY_i, gdk.KEY_I:
				rbINS.SetActive(true)
				return true
			case gdk.KEY_f, gdk.KEY_F:
				rbFEE.SetActive(true)
				return true
			case gdk.KEY_p, gdk.KEY_P:
				rbPOW.SetActive(true)
				return true
			}
		}
		return false
	}

	// Attach to BOTH window and entry; return bool to stop default actions
	win.Connect("key-press-event", func(_ *gtk.Window, e *gdk.Event) bool {
		ke := gdk.EventKey{Event: e}
		return handleKey(ke.KeyVal(), ke.State())
	})
	entry.Connect("key-press-event", func(_ *gtk.Entry, e *gdk.Event) bool {
		ke := gdk.EventKey{Event: e}
		return handleKey(ke.KeyVal(), ke.State())
	})

	win.ShowAll()
	gtk.Main()
}

