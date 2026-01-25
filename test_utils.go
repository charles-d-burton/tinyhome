package tinyhome

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || find(s, substr))
}

func find(s, substr string) bool {
	for i := 0; i < len(s)-len(substr)+1; i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
