package images_test

import "testing"

func TestImagesSuite(t *testing.T) {
	t.Run("Health Route", TestHealthRoute)
}