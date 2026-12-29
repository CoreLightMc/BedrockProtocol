package types

var soundNames = func() map[int64]string {
	m := make(map[int64]string, len(LevelSoundEvent_SOUND_IDS))
	for k, v := range LevelSoundEvent_SOUND_IDS {
		m[v] = k
	}
	return m
}()

// Newer clients are sent the names of sounds instead of their numbers.

func LevelSoundEvent_ToId(name string) int64 {
	if id, ok := LevelSoundEvent_SOUND_IDS[name]; ok {
		return id
	}
	return -1
}
func LevelSoundEvent_ToString(id int64) string {
	if s, ok := soundNames[id]; ok {
		return s
	}
	return "unknown"
}
