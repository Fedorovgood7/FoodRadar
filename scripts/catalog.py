"""Read-only check of the published catalog against the live database and frontend."""
import json
from urllib.request import Request, urlopen


def api(path, payload=None):
    req = Request("http://127.0.0.1:3000/api/v1/" + path,
                  json.dumps(payload).encode() if payload else None,
                  {"Content-Type": "application/json", "X-FoodRadar": "1"})
    with urlopen(req, timeout=15) as response:
        return json.load(response)


products = {(i["name"], i["unit"]) for i in api("ingredients")}
recipes = api("recipes")
assert len(recipes) >= 13
assert len({r["ID"] for r in recipes}) == len(recipes)
for r in recipes:
    assert api("recipes/" + str(r["ID"])) == r
    assert r["Steps"] and r["URL"] and r["Quality"]
    assert all((p["Name"], p["Unit"]) in products for p in r["Parts"])
    lots = [dict(canonical=p["Name"], unit=p["Unit"], quantity=p["Amount"] * 2)
            for p in r["Parts"]]
    matches = api("recipes/match", dict(servings=2, lots=lots, equipment=r["Tools"]))
    row = next(m for m in matches if m["ID"] == r["ID"])
    assert row["Score"] == 100 and row["Group"] == "Можно приготовить сейчас", row
for image in {r["Image"] for r in recipes}:
    with urlopen("http://127.0.0.1:3000/" + image, timeout=10) as response:
        assert response.headers["Content-Type"].startswith("image/")
print(f"Catalog OK: {len(recipes)} recipes, {len(products)} products")
