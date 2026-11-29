package main

import (
	"context"
	"log"
	"time"
	"math/rand"

    "github.com/wailsapp/wails/v2/pkg/runtime"

	"Tumai/go/sheet"
	"Tumai/go/file_roller"
)


const (
	pNshuf = 0 // non-shuffled (order as in file)
	pShuf  = 1 // shuffled

	pAll   = 0 // both mastered and not mastered
	pMast  = 1 // mastered only
	pNmast = 2 // not mastered only
)



// App struct
type App struct {
	ctx context.Context

	list []file_roller.Entry
	reme []sheet.Reme
	irem int
	sb sheet.Scoreboard
	what bool
	order int
	filter int
	rem_prox [2][3][]int
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx


    a.list = file_roller.Read_list (a.list)
    rand.Seed (time.Now ().UnixNano () )

}


func (a *App) Exit_app () {
    runtime.Quit (a.ctx)
}

func (a *App) Get_list () (list []file_roller.Entry) {

//    a.list = file_roller.Read_list (a.list)

    return a.list
}


func (a *App) AddList () () {
    path, err := a.Pick_file ()
    if err != nil {
        log.Println (err)
    }
    if path == "" {
        log.Println ("No file chosen.")
        return
    }

    log.Println ("Picking file:", path)
    a.list = file_roller.Add_list (path, a.list)
}

func (a *App) RemoveList (i int) () {
    a.list = append (a.list[:i], a.list[i+1:]...)
}

func (a *App) SaveList () {
    if !file_roller.Save_list (a.list) {
        log.Println ("Could not save Tumai file at:", file_roller.List_file_path)
    }
}




func (a *App) Run_file (i int) int {
    _, ti := file_roller.Get_time ()
    a.list[i].Date_accessed = ti
    a.reme = sheet.Run_sheet (a.list[i])
    a.irem = 0
    a.sb.All = len (a.reme)
    a.what = false

    a.order = pNshuf
    a.filter = pAll
    a.update_proxy ()
    a.Update_score ()
    return a.sb.All
}


func (a *App) Get_score () (sheet.Scoreboard) {
    a.Update_score ()
    return a.sb
}

func (a *App) Update_score () {

    proxy := a.active_proxy ()
    a.sb.All = len (proxy)

    reviewed := a.irem
    if reviewed > a.sb.All {
        reviewed = a.sb.All
    }
    if reviewed < 0 {
        reviewed = 0
    }

    a.sb.Reviewed = reviewed
    a.sb.Correct = 0
    a.sb.Wrong = 0

    for _, card_id := range proxy [:reviewed] {
        if card_id >= 0 && card_id < len (a.reme) && a.reme[card_id].Mastered {
            a.sb.Correct++
        }
    }
    a.sb.Wrong = a.sb.Reviewed - a.sb.Correct
}



func (a *App) Get_card () (sheet.Reme) {

    if len (a.reme) < 1 {
        log.Println ("get_card () got empty array")
        return sheet.Reme{}
    }

    pid := a.card_index ()
    if pid < 0 || pid >= len (a.reme) {
        log.Println ("get_card () got proxy index outside of reme array")
        return sheet.Reme{}
    }

    return a.reme[pid]
}


func (a *App) RidSheet () {
    a.reme = nil
    a.rem_prox = [2][3][]int{}
}



func (a *App) Pick_file() (string, error) {
    path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
        Title: "Select a file",
        // optional filters:
        Filters: []runtime.FileFilter{
            {DisplayName: "All files", Pattern: "*"},
            {DisplayName: "ODF Spreadsheet (*.ods)", Pattern: "*.ods"},
            {DisplayName: "Excel (*.xlsx)", Pattern: "*.xlsx"},
            {DisplayName: "Excel '97 (*.xls)", Pattern: "*.xls"},
        },
    })
    if err != nil {
        return "", err
    }
    return path, nil // empty string if user cancelled
}





func (a *App) SaveSheet () {
    sheet.Save_sheet (a.reme)
}


func (a *App) Next_card () (sheet.Reme) {
    pid := a.card_index ()
    if pid >= 0 && pid < len (a.reme) {
        a.reme[pid].Mastered = false
    }
    if a.irem < len (a.active_proxy ())-1 {
        a.irem++
    }
    return a.Get_card ()
}


func (a *App) Learn_card () (sheet.Reme) {
    pid := a.card_index ()
    if pid >= 0 && pid < len (a.reme) {
        a.reme[pid].Mastered = true
    }
    if a.irem < len (a.active_proxy ())-1 {
        a.irem++
    }
    return a.Get_card ()
}


func (a *App) Previous_card () (sheet.Reme) {
    if a.irem > 0 {
        a.irem--
    }

    return a.Get_card ()

}



func (a *App) SwitchWhat () bool {
    a.what = !a.what
    return a.what
}

func (a *App) GetWhat () bool {
    return a.what
}


func (a *App) SwitchSelect ()  int {
    a.filter = (a.filter + 1) % 3
    a.irem = 0
    a.update_proxy ()
    a.Update_score ()
    return a.filter
}


func (a *App) SwitchOrder () bool {

    if a.order == pShuf {
        a.order = pNshuf
    } else {
        a.order = pShuf
        a.update_proxy ()
    }

    a.irem = 0
    a.Update_score ()

    ret := a.order == pShuf
    return ret
}



func (a *App) card_index() int {
    prox := a.active_proxy ()

    if len (prox) == 0 {
        log.Println ("card_index () got empty array")
        return -1
    }

    if a.irem < 0 {
        return prox[0]
    }

    if a.irem >= len (prox) {
        return prox[len (prox)-1]
    }

    return prox[a.irem]
}


func (a *App) active_proxy () []int {
    return a.rem_prox[a.order][a.filter]
}


func (a *App) update_proxy () {
    all := make ([]int, 0, len (a.reme))
    mast := make ([]int, 0, len (a.reme))
    nmast := make ([]int, 0, len (a.reme))

    for i, r := range a.reme {
        all = append (all, i)
        if r.Mastered {
            mast = append (mast, i)
        } else {
            nmast = append (nmast, i)
        }
    }

    a.rem_prox[pNshuf][pAll] = all
    a.rem_prox[pNshuf][pMast] = mast
    a.rem_prox[pNshuf][pNmast] = nmast

    a.rem_prox[pShuf][pAll] = shuffle_deck (all)
    a.rem_prox[pShuf][pMast] = shuffle_deck (mast)
    a.rem_prox[pShuf][pNmast] = shuffle_deck (nmast)
}


func shuffle_deck (in []int) []int {

    out := make ([]int, len (in))
    copy (out, in)

    for i := len (out) - 1; i > 0; i-- {
        j := rand.Intn (i+1)
        out[i], out[j] = out[j], out[i]
    }

    return out
}