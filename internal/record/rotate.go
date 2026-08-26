package record

import "os"

func (r *Recorder) Rotate() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current != nil {
		if err := r.current.Close(); err != nil {
			return err
		}
		r.current = nil
	}
	backup := r.path + ".1"
	_ = os.Remove(backup)
	if err := os.Rename(r.path, backup); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return nil
}
