
type Message struct {
    Zone      string
    Body      []byte
    CreatedAt time.Time
}

buffer := make(chan Message, 1000)

// buffer qui permet de stocker les messages entrants avant de les traiter


go func() {
	for {
		select {
		case msg := <-buffer:
			processMessage(msg)
		default:
			// Si le buffer est vide, on peut faire une pause pour éviter de surcharger le CPU
			time.Sleep(10 * time.Millisecond)
		}
	}
}()

