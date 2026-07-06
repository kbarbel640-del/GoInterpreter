package main

import (
    "fmt"
    "github.com/kbarbel640-del/GoInterpreter/internal/utils"
    "github.com/kbarbel640-del/GoInterpreter/internal/voice"
)

func main() {
    // 1. Config laden
    config := &utils.Config{
        Voice: utils.VoiceConfig{
            ActiveTranscribeModel: "local-espeak", // oder "mistral-voxtral"
            ActiveTTSModel:        "local-espeak", // oder "mistral-voxtral"
            NarratorEnabled:       true,
            VoiceModeEnabled:      true,
        },
    }

    // 2. EngineManager erstellen
    em, err := voice.NewEngineManager(config)
    if err != nil {
        panic(err)
    }

    // 3. Test: Text zu Sprache (über em.TTS.Speak)
    if err := em.TTS.Speak("Hallo Klaus, die Sprachsteuerung funktioniert!"); err != nil {
        fmt.Printf("Fehler: %v\n", err)
        return
    }

    fmt.Println("✅ TTS-Test erfolgreich!")
}
