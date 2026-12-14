# demo.ps1: the whole shop, end to end, one line per step.
#
#   Terminal 1: go run ./cmd/api        (MAIL_OUTBOX_FILE=outbox.jsonl in .env)
#   Terminal 2: go run ./cmd/fakepay
#   Terminal 3: .\scripts\demo.ps1
#
# A new customer signs up, verifies the email, buys the cheapest product in
# stock and pays through fakepay; staff ships the order, a manager refunds it
# and the owner reads today's sales report. Needs the demo accounts
# (go run ./cmd/api -seed-demo). Stops at the first error.
param(
    [string]$Api = "http://localhost:8095",
    [string]$Gateway = "http://localhost:8096",
    [string]$Outbox = "outbox.jsonl", # MAIL_OUTBOX_FILE, next to go.mod
    [string]$OwnerPassword = "owner-pass-123",
    [string]$DemoPassword = "demo-pass-123"
)
$ErrorActionPreference = "Stop"
$A = "$Api/api/v1"
$script:n = 0

# Step prints one numbered line: " 7 cart      Rubik's Cube 3x3 x1 ..."
function Step([string]$what, [string]$text) {
    $script:n++
    "{0,2} {1,-9} {2}" -f $script:n, $what, $text
}

# Call sends one request and returns the JSON answer. On an error status it
# prints the API's error body and stops the script.
function Call([string]$method, [string]$path, $body = $null, [string]$token = "", [hashtable]$headers = @{}) {
    if ($token) { $headers["Authorization"] = "Bearer $token" }
    $req = @{ Method = $method; Uri = "$A$path"; Headers = $headers }
    if ($null -ne $body) {
        $req.ContentType = "application/json"
        $req.Body = $body | ConvertTo-Json -Compress
    }
    try {
        Invoke-RestMethod @req
    } catch {
        $code = $_.Exception.Response.StatusCode.value__
        "FAILED: $method $path -> HTTP $code $($_.ErrorDetails.Message)"
        exit 1
    }
}

function Login([string]$email, [string]$password) {
    (Call POST "/auth/login" @{ email = $email; password = $password }).access_token
}

# 0. Both servers up? curl.exe prints 000 when nothing answers.
foreach ($url in "$Api/healthz", "$Gateway/api/validate") {
    if ((curl.exe -s -o NUL -w "%{http_code}" $url) -eq "000") { "FAILED: nothing answers at $url"; exit 1 }
}

# 1-5. Sign up, log in, verify the email with the token from the outbox file.
$email = "demo-" + (Get-Date -Format "yyyyMMdd-HHmmss") + "@shop.test"
$password = "demo-buyer-123"
$user = Call POST "/auth/register" @{ name = "Demo Buyer"; email = $email; password = $password }
Step "register" "$email is user $($user.id) ($($user.role))"
$customer = Login $email $password
Step "login" "customer logged in"
$null = Call POST "/auth/verify-email/request" -token $customer
Step "email" "verification email requested"

# From Lesson 23 a background worker sends emails, so the line comes a moment
# later: look again every half second, for up to 15 seconds.
$file = Join-Path (Split-Path $PSScriptRoot) $Outbox
$token = $null
$watch = [Diagnostics.Stopwatch]::StartNew()
while (-not $token -and $watch.Elapsed.TotalSeconds -lt 15) {
    if (Test-Path $file) {
        foreach ($line in Get-Content $file -Encoding UTF8) {
            $m = try { $line | ConvertFrom-Json } catch { $null } # a line still being written
            if ($m.to -eq $email -and $m.subject -eq "Verify your email" -and $m.body -match "token=(\S+)") {
                $token = $Matches[1]
            }
        }
    }
    if (-not $token) { Start-Sleep -Milliseconds 500 }
}
if (-not $token) { "FAILED: no verify email for $email in $file after 15 s (is MAIL_OUTBOX_FILE set?)"; exit 1 }
Step "outbox" ("token found in {0} after {1:N1} s" -f $Outbox, $watch.Elapsed.TotalSeconds)
$null = Call POST "/auth/verify-email" @{ token = $token }
$me = Call GET "/auth/me" -token $customer
Step "verify" "email_verified: $($me.email_verified)"

# 6-8. Address, cart, checkout.
$address = Call POST "/addresses" @{ name = "Demo Buyer"; phone = "01700000000"; line = "House 1, Road 1"; city = "Dhaka" } $customer
Step "address" "address $($address.id) added"
$product = (Call GET "/products?in_stock=true&sort=price&per_page=1").data[0]
$cart = Call POST "/cart/items" @{ product_id = $product.id; quantity = 1 } $customer
Step "cart" "$($product.name) x1, subtotal $($cart.subtotal_paisa) paisa"
$key = [guid]::NewGuid().ToString()
$order = Call POST "/orders" @{ address_id = $address.id } $customer @{ "Idempotency-Key" = $key }
Step "checkout" "order $($order.id) $($order.status), total $($order.total_paisa) paisa"

# 9-11. Pay: open a payment, press Pay on fakepay, the IPN marks the order paid.
$pay = Call POST "/orders/$($order.id)/pay" -token $customer
Step "pay" "$($pay.tran_id) $($pay.payment_url)"
$code = curl.exe -s -o NUL -w "%{http_code}" -X POST "$($pay.payment_url)/complete?result=success"
Step "gateway" "Pay pressed on fakepay: HTTP $code"
$order = Call GET "/orders/$($order.id)" -token $customer
Step "paid" "order $($order.id) is $($order.status), paid_at $($order.paid_at)"

# 12-15. Staff moves it on, a manager refunds it.
$staff = Login "staff@shop.test" $DemoPassword
foreach ($s in "processing", "shipped", "delivered") {
    $order = Call PATCH "/orders/$($order.id)/status" @{ status = $s } $staff
    Step "staff" "order $($order.id) is $($order.status)"
}
$manager = Login "manager@shop.test" $DemoPassword
$order = Call PATCH "/orders/$($order.id)/status" @{ status = "refunded" } $manager
Step "manager" "order $($order.id) is $($order.status)"

# 16. The owner reads today's report (a day in Dhaka, like the API counts it).
$owner = Login "owner@shop.test" $OwnerPassword
$today = [TimeZoneInfo]::ConvertTimeBySystemTimeZoneId([DateTime]::UtcNow, "Bangladesh Standard Time").ToString("yyyy-MM-dd")
$r = Call GET "/reports/sales?from=$today&to=$today" -token $owner
Step "report" ("{0}: sales {1} orders {2} paisa, refunded {3} orders {4} paisa" -f $today,
    $r.sales.orders, $r.sales.total_paisa, $r.refunded.orders, $r.refunded.total_paisa)
