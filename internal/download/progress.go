package download

type Progress struct {
	Downloaded int64
	Total      int64
}

type progressWriter struct {
	downloaded int64
	total      int64
	report     func(Progress)
}

func (w *progressWriter) Write(p []byte) (int, error) {
	n := len(p)

	w.downloaded += int64(n)

	if w.report != nil {
		w.report(Progress{
			Downloaded: w.downloaded,
			Total:      w.total,
		})
	}

	return n, nil
}
