package images

import "testing"

func TestImagesSuite(t *testing.T) {
	t.Run("health transport", TestHealthRoute)
}

