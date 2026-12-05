package main

type strs struct {
	Shutdown, Restart, After, At           string
	UnitH, UnitM, UnitHAt, UnitMAt         string
	Quick                                  string
	QuickBtns                              [4]string
	Start, Cancel                          string
	NoneScheduled                          string
	WillShutdown, WillRestart              string // %s = when
	Today, Tomorrow, OnDate                string // %s = time (OnDate: date, time)
	HintPending, Now                       string
	Cancelled, NothingToCancel             string
	ZeroTime, CantRun, Refused, CantCancel string
	Code, Comment                          string
}

var langs = map[string]*strs{
	"ro": {
		Shutdown: "Oprire", Restart: "Repornire", After: "Peste", At: "La ora",
		UnitH: "ore", UnitM: "min", UnitHAt: "ora", UnitMAt: "min",
		Quick:         "Rapid (pornește imediat)",
		QuickBtns:     [4]string{"30 min", "1 oră", "2 ore", "3 ore"},
		Start:         "Programează",
		Cancel:        "Anulează oprirea",
		NoneScheduled: "Nicio oprire programată",
		WillShutdown:  "Calculatorul se va opri %s",
		WillRestart:   "Calculatorul va reporni %s",
		Today:         "azi la %s", Tomorrow: "mâine la %s", OnDate: "pe %s la %s",
		HintPending:     "Poți închide fereastra — oprirea rămâne programată.",
		Now:             "Se oprește acum…",
		Cancelled:       "Oprirea programată a fost anulată.",
		NothingToCancel: "Nu era nicio oprire programată.",
		ZeroTime:        "Setează un timp mai mare decât 0.",
		CantRun:         "Nu am putut porni shutdown.exe:",
		Refused:         "Windows a refuzat comanda:",
		CantCancel:      "Nu am putut anula:",
		Code:            "cod",
		Comment:         "Programat din ShutDown.",
	},
	"ru": {
		Shutdown: "Выключение", Restart: "Перезагрузка", After: "Через", At: "Ко времени",
		UnitH: "ч", UnitM: "мин", UnitHAt: "ч", UnitMAt: "мин",
		Quick:         "Быстро (запуск сразу)",
		QuickBtns:     [4]string{"30 мин", "1 час", "2 часа", "3 часа"},
		Start:         "Запланировать",
		Cancel:        "Отменить",
		NoneScheduled: "Выключение не запланировано",
		WillShutdown:  "Компьютер выключится %s",
		WillRestart:   "Компьютер перезагрузится %s",
		Today:         "сегодня в %s", Tomorrow: "завтра в %s", OnDate: "%s в %s",
		HintPending:     "Окно можно закрыть — таймер продолжит работать.",
		Now:             "Выключение…",
		Cancelled:       "Запланированное выключение отменено.",
		NothingToCancel: "Запланированного выключения не было.",
		ZeroTime:        "Укажите время больше 0.",
		CantRun:         "Не удалось запустить shutdown.exe:",
		Refused:         "Windows отклонил команду:",
		CantCancel:      "Не удалось отменить:",
		Code:            "код",
		Comment:         "Запланировано в ShutDown.",
	},
	"en": {
		Shutdown: "Shut down", Restart: "Restart", After: "After", At: "At time",
		UnitH: "h", UnitM: "min", UnitHAt: "h", UnitMAt: "min",
		Quick:         "Quick (starts right away)",
		QuickBtns:     [4]string{"30 min", "1 hour", "2 hours", "3 hours"},
		Start:         "Schedule",
		Cancel:        "Cancel shutdown",
		NoneScheduled: "No shutdown scheduled",
		WillShutdown:  "PC will shut down %s",
		WillRestart:   "PC will restart %s",
		Today:         "today at %s", Tomorrow: "tomorrow at %s", OnDate: "on %s at %s",
		HintPending:     "You can close this window — the timer keeps running.",
		Now:             "Shutting down…",
		Cancelled:       "Scheduled shutdown cancelled.",
		NothingToCancel: "There was no scheduled shutdown.",
		ZeroTime:        "Set a time greater than 0.",
		CantRun:         "Could not start shutdown.exe:",
		Refused:         "Windows refused the command:",
		CantCancel:      "Could not cancel:",
		Code:            "code",
		Comment:         "Scheduled with ShutDown.",
	},
}

var langOrder = []string{"ro", "ru", "en"}
