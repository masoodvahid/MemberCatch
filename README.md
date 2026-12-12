# MemberCatch
Iranian Messenger Member Catch

برنامه دسکتاپ (macOS) برای مدیریت انتشار پست، بازنشر و کمپین‌های رپورتاژ در ایتا و بله.
ساخته‌شده با Go و [Wails v2](https://wails.io). رابط کاربری HTML/CSS/JS ساده و بدون فریم‌ورک است (بدون npm).

## وضعیت
- [x] مرحله ۱: حساب‌ها (ایتایار برای ایتا، Bot API برای بله)، کانال‌های مقصد، صف انتشار و زمان‌بندی
- [x] تم تاریک/روشن، تاریخ شمسی و وقت تهران، نمودار آمار اعضا، تنظیمات هوش مصنوعی (AvalAI)
- [ ] مرحله ۲: پایش کانال‌های منبع، بازنویسی متن، صف بازبینی
- [ ] مرحله ۳: کمپین‌های رپورتاژ (بازدید، CPM، هزینه هر عضو)
- [ ] مرحله ۴: شبکه ادمین‌ها و تعرفه‌ها

## نصب (یک‌بار، روی مک)
```bash
# ۱. ابزارهای پایه
xcode-select --install          # اگر قبلاً نصب نشده
brew install go

# ۲. میرور ماژول‌های Go (proxy.golang.org از ایران 403 می‌دهد)
go env -w GOPROXY=https://goproxy.cn,https://goproxy.io,direct
go env -w GOSUMDB="sum.golang.org https://goproxy.cn/sumdb/sum.golang.org"

# ۳. Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.2
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc && source ~/.zshrc
wails doctor                    # باید بدون خطای Required باشد
```
اگر میرورها در دسترس نبودند، قبل از دستورها پراکسی خودتان را بدهید: `export HTTPS_PROXY=http://127.0.0.1:<پورت>`

## اجرا
```bash
cd ~/Documents/GitHub/MemberCatch
go test ./internal/...          # تست‌ها
wails dev                       # اجرای آزمایشی (تغییرات فرانت با رفرش دیده می‌شود)
```

## ساخت نسخه نهایی
```bash
wails build                     # خروجی: build/bin/MemberCatch.app
open build/bin/MemberCatch.app
```
برای نصب، `MemberCatch.app` را به پوشه Applications بکشید. چون برنامه امضا نشده، بار اول macOS اجازه نمی‌دهد: روی آن راست‌کلیک ← Open ← Open.

## راه‌اندازی اولیه در برنامه
۱. «حساب‌ها و کانال‌ها» ← افزودن حساب: توکن ایتایار (از eitaayar.ir) یا توکن ربات بله (از @botfather در بله). توکن پیش از ذخیره با سرور تست می‌شود.
۲. ایتایار یا ربات بله را ادمین کانال کنید، سپس کانال مقصد را با شناسه (مثلاً `@channel`) و امضا تعریف کنید.
۳. «صف انتشار»: پست بنویسید، کانال‌ها را انتخاب کنید و منتشر یا زمان‌بندی کنید.

## تنظیمات داخل برنامه
- **هوش مصنوعی:** تنظیمات ← آدرس API (پیش‌فرض `https://api.avalai.ir/v1`)، مدل (پیش‌فرض `gpt-4o-mini`)، کلید API از پنل avalai.ir. بخش «تست بازنویسی» برای آزمایش پرامپت است.
- **آمار اعضا:** بله از `getChatMemberCount` ربات؛ ایتا از صفحه عمومی `eitaa.com/<username>` (فقط کانال‌های عمومی). برای کانال ایتا «نام کاربری عمومی» را در فرم کانال وارد کنید. فاصله ثبت خودکار در تنظیمات (پیش‌فرض ۶ ساعت).
- **تاریخ‌ها:** همه شمسی و به وقت تهران؛ زمان‌بندی پست هم با تاریخ شمسی وارد می‌شود (مثلاً ۱۴۰۵/۰۹/۲۵ و ۲۰:۰۰).

## ساختار
```
main.go                 راه‌اندازی Wails و پنجره
app.go                  متدهایی که رابط کاربری صدا می‌زند (window.go.main.App.*)
internal/store          SQLite (modernc، بدون CGO) و migrationها
internal/platform       کلاینت ایتایار و بله
internal/publisher      ارسال پست‌های سررسیده در پس‌زمینه (هر ۲۰ ثانیه)
internal/stats          ثبت تعداد اعضا و ساخت سری روزانه/ماهانه شمسی
internal/jalali         تبدیل تاریخ میلادی/شمسی و منطقه زمانی تهران
internal/ai             کلاینت سازگار با OpenAI برای بازنویسی متن (AvalAI)
internal/secrets        نگهداری توکن‌ها در Keychain مک
frontend/dist           رابط کاربری (index.html، style.css، app.js، فونت وزیرمتن)
```

## داده‌ها
- دیتابیس: `~/Library/Application Support/MemberCatch/data.db`
- توکن‌ها در دیتابیس ذخیره نمی‌شوند؛ در Keychain با نام سرویس `MemberCatch` هستند.

## نکات API
- ایتایار: `POST https://eitaayar.ir/api/{TOKEN}/sendMessage | sendFile | getMe` — فقط ارسال؛ خواندن پست، بازدید یا تعداد اعضا ندارد.
- بله: `https://tapi.bale.ai/bot{TOKEN}/{method}` (سازگار با Bot API تلگرام). کپشن بالای ۱۰۲۴ کاراکتر جدا فرستاده می‌شود.

فونت وزیرمتن تحت مجوز SIL OFL است (`frontend/dist/fonts/OFL.txt`).
