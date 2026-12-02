package utils

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/pkg/configs"
)

func call(t *testing.T, app *fiber.App, target string) (int, string) {
	t.Helper()
	resp, err := app.Test(httptest.NewRequest("GET", target, nil), fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestResponsesBaseline(t *testing.T) {
	app := fiber.New()
	app.Get("/s", func(c fiber.Ctx) error { return NewSuccessResponse(c, "", map[string]int{"a": 1}) })
	app.Get("/s2", func(c fiber.Ctx) error { return NewSuccessResponse(c, "custom", nil) })
	app.Get("/e", func(c fiber.Ctx) error { return NewErrorResponse(c, "", nil) })
	app.Get("/e2", func(c fiber.Ctx) error { return NewErrorResponse(c, "bad", "d") })

	cases := []struct {
		path, code, msg string
	}{
		{"/s", configs.API_SUCCESS_CODE, "The process was successful"},
		{"/s2", configs.API_SUCCESS_CODE, "custom"},
		{"/e", configs.API_ERROR_CODE, "The process was failed"},
		{"/e2", configs.API_ERROR_CODE, "bad"},
	}
	for _, tc := range cases {
		status, body := call(t, app, tc.path)
		if status != 200 { // errors are intentionally HTTP 200 (baseline)
			t.Errorf("%s status %d", tc.path, status)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(body), &m); err != nil {
			t.Fatalf("%s: %v (%s)", tc.path, err, body)
		}
		if len(m) != 3 || m["status_code"] != tc.code || m["status_message"] != tc.msg {
			t.Errorf("%s body %s", tc.path, body)
		}
		if _, ok := m["data"]; !ok {
			t.Errorf("%s missing data key", tc.path)
		}
	}
}

func TestMapQueryParamsBaseline(t *testing.T) {
	type F struct {
		Name string `json:"name"`
		City string `json:"city"`
	}
	app := fiber.New()
	app.Get("/q", func(c fiber.Ctx) error {
		return c.JSON(MapQueryParamsToMap(c, &F{}))
	})
	// existing behaviour: value is looked up a second time using the first value as key.
	_, body := call(t, app, "/q?name=foo")
	if body != `{"Name":""}` {
		t.Errorf("name=foo => %s", body)
	}
	_, body = call(t, app, "/q?name=foo&foo=bar")
	if body != `{"Name":"bar"}` {
		t.Errorf("name=foo&foo=bar => %s", body)
	}
	_, body = call(t, app, "/q")
	if body != `{}` {
		t.Errorf("empty => %s", body)
	}
}

func TestSubjectBaseline(t *testing.T) {
	app := fiber.New()
	app.Get("/sub", func(c fiber.Ctx) error {
		if v := c.Query("v"); v != "" {
			if v == "int" {
				c.Locals("sub", 5)
			} else {
				c.Locals("sub", v)
			}
		}
		id, err := ParseSubjectUUID(c)
		if err != nil {
			return c.SendString("ERR:" + err.Error() + ":" + GetLocalAsString(c, "sub"))
		}
		return c.SendString(id.String())
	})
	const u = "0190e0c8-7b53-7a3a-8b8c-1d2e3f4a5b6c"
	for q, want := range map[string]string{
		"":        "ERR:user is not authorized:",
		"?v=nope": "ERR:user is not authorized:nope",
		"?v=int":  "ERR:user is not authorized:",
		"?v=" + u: u,
	} {
		if _, body := call(t, app, "/sub"+q); body != want {
			t.Errorf("%q => %q want %q", q, body, want)
		}
	}
}
