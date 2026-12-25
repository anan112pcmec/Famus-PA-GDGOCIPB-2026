package rate_limit_cache

func copyInt64(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// get mengambil salinan satu field di bawah lock.
func (m *ModelRateLimit) get(field func() *int64) *int64 {
	m.Mutex.Lock()
	defer m.Mutex.Unlock()
	return copyInt64(field())
}

func (m *ModelRateLimit) GetRpm() *int64 {
	if m == nil {
		return nil
	}
	return m.get(func() *int64 { return m.Rpm })
}

func (m *ModelRateLimit) GetRpd() *int64 {
	if m == nil {
		return nil
	}
	return m.get(func() *int64 { return m.Rpd })
}

func (m *ModelRateLimit) GetTpm() *int64 {
	if m == nil {
		return nil
	}
	return m.get(func() *int64 { return m.Tpm })
}

func (m *ModelRateLimit) GetITpm() *int64 {
	if m == nil {
		return nil
	}
	return m.get(func() *int64 { return m.ITpm })
}

func (m *ModelRateLimit) GetRTpm() *int64 {
	if m == nil {
		return nil
	}
	return m.get(func() *int64 { return m.RTpm })
}

func (m *ModelRateLimit) GetRespClassificationTextOnlyPerMessage() *int64 {
	if m == nil {
		return nil
	}
	return m.get(func() *int64 { return m.RespClassificationTextOnlyPerMessage })
}

func (m *ModelRateLimit) GetRespAnswer() *int64 {
	if m == nil {
		return nil
	}
	return m.get(func() *int64 { return m.RespAnswer })
}

func (m *ModelRateLimit) GetRespClassificationTextWithMediaPerMessage() *int64 {
	if m == nil {
		return nil
	}
	return m.get(func() *int64 { return m.RespClassificationTextWithMediaPerMessage })
}

func (m *ModelRateLimit) GetRespContactClassificationPerMessage() *int64 {
	if m == nil {
		return nil
	}
	return m.get(func() *int64 { return m.RespContactClassificationPerMesage })
}
