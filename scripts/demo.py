"""Run a purchase, fulfillment, and review against the local API."""

import argparse
from datetime import datetime, timedelta, timezone
import getpass
import json
import os
import sys
import urllib.error
import urllib.request
import uuid


def call(base, method, path, payload=None, token=None):
    headers = {"Accept": "application/json"}
    data = None
    if payload is not None:
        headers["Content-Type"] = "application/json"
        data = json.dumps(payload).encode()
    if token:
        headers["Authorization"] = f"Bearer {token}"
    request = urllib.request.Request(base + path, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=10) as response:
            body = response.read()
            return json.loads(body) if body else None
    except urllib.error.HTTPError as error:
        message = error.read().decode()
        raise RuntimeError(f"{method} {path} returned {error.code}: {message}") from error


def demo(base, admin_email, admin_password):
    suffix = uuid.uuid4().hex[:10]
    customer = f"learner_{suffix}"
    email = customer + "@example.test"
    customer_password = uuid.uuid4().hex
    v1 = base.rstrip("/") + "/v1"

    admin = call(v1, "POST", "/auth/login", {"email": admin_email, "password": admin_password})
    admin_token = admin.get("access_token")
    if not admin_token:
        raise RuntimeError("The demo uses an admin account with password-only sign-in.")
    call(v1, "POST", "/auth/register", {
        "email": email, "username": customer, "password": customer_password,
    })
    buyer = call(v1, "POST", "/auth/login", {"email": email, "password": customer_password})
    buyer_token = buyer["access_token"]

    category = call(v1, "POST", "/categories", {"name": f"Demo gear {suffix}"}, admin_token)
    product = call(v1, "POST", "/products", {
        "name": "Canvas backpack", "category_id": category["id"], "base_price_minor": 1_000,
        "description": "Sample catalog item", "quantity": 8,
    }, admin_token)
    product_path = "/products/" + product["id"]
    variant = call(v1, "POST", product_path + "/variants", {
        "variant_name": "Color", "variant_value": "Navy", "price_adjustment_minor": 200,
    }, admin_token)
    coupon = "DEMO-" + suffix.upper()
    now = datetime.now(timezone.utc)
    call(v1, "POST", "/admin/coupons", {
        "code": coupon, "discount_type": "percent", "discount_value": 10,
        "start_date": (now - timedelta(minutes=5)).isoformat(),
        "end_date": (now + timedelta(days=1)).isoformat(),
    }, admin_token)

    cart = call(v1, "POST", "/carts", token=buyer_token)
    call(v1, "POST", f"/carts/{cart['id']}/items", {
        "product_id": product["id"], "variant_id": variant["id"], "quantity": 2,
    }, buyer_token)
    order = call(v1, "POST", "/orders/checkout", {
        "coupon_code": coupon,
        "billing": {"address": "1 Example Street", "email": email, "phone": "5550100", "method": "demo"},
        "shipping": {"address": "1 Example Street", "method": "standard"},
    }, buyer_token)
    order_path = "/orders/" + order["id"]
    if order["total_amount"] != 2_660:
        raise RuntimeError(f"Unexpected order total: {order['total_amount']}")
    payment = call(v1, "POST", order_path + "/payments", {"method": "demo"}, buyer_token)
    call(v1, "POST", order_path + "/ship", {"tracking_number": "DEMO-" + suffix}, admin_token)
    delivered = call(v1, "POST", order_path + "/deliver", token=admin_token)
    review = call(v1, "POST", product_path + "/reviews", {
        "rating": 5, "comment": "Example purchase review",
    }, buyer_token)
    call(v1, "PUT", f"/admin/reviews/product/{review['id']}/status", {"status": "published"}, admin_token)
    reviews = call(v1, "GET", product_path + "/reviews")
    if len(reviews) != 1:
        raise RuntimeError("Published review is missing.")
    print(json.dumps({
        "order_id": order["id"],
        "variant_id": variant["id"],
        "subtotal_minor": order["subtotal_minor"],
        "discount_minor": order["discount_minor"],
        "shipping_minor": order["shipping_minor"],
        "paid_minor": payment["amount_minor"],
        "order_status": delivered["status"],
        "published_reviews": len(reviews),
    }, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base-url", default="http://127.0.0.1:8080")
    parser.add_argument("--admin-email", default=os.getenv("BOOTSTRAP_ADMIN_EMAIL"))
    args = parser.parse_args()
    admin_email = args.admin_email or input("Admin email: ")
    password = os.getenv("BOOTSTRAP_ADMIN_PASSWORD") or getpass.getpass("Admin password: ")
    try:
        demo(args.base_url, admin_email, password)
    except (RuntimeError, urllib.error.URLError) as error:
        sys.exit(str(error))
