# 🏁 EloCode Geliştirme Planı

## Proje durumu (28 Aralık 2026)
Pazar araştırmasından sonra ana ürün değişti: önce yapay zekâ için maskeleme, ikinci sırada insana sorma. Proje henüz herkese açık yayına hazır değil: eksikler en alttaki "Sıradaki adım" bölümünde.

---

## 🚀 Tamamlanan Fazlar ve Mühendislik Detayları

### ✅ Faz 1: Rust Anonymizer Engine (Gizliliğin Kalbi - Tamamlandı)
- [x] Tree-sitter AST & Regex hibrit analiz entegrasyonu (8 dilde semaktik kod okuma).
- [x] Gelişmiş sır avcısı (Google Cloud Key, AWS, Azure, Slack Token, Docker Auth blokları).
- [x] Özel IP Aralıkları algılama (`10.x.x.x`, `172.16-31.x.x`) & Bağlam sezicisi (`is_test_context`, `is_example_value`).
- [x] Tüm dil grupları için zenginleştirilmiş entegre test suitleri ve fikse örnekler (`tests/fixtures`).

### ✅ Faz 2: Real-Time Matchmaking & Arena Backend (Tamamlandı)
- [x] Go (Fiber) API Gateway & WebSocket anlık odalar motoru (`rooms map[string]map[string]*Client`).
- [x] Glicko-2 Elo rütbe motoru (zorluk seviyesine dinamik K-faktörü, asker/solver ödül mekaniği).
- [x] Dil ve puan skalası nezdinde ustaları filtreleyen eşleşme akışı (`ShouldRouteToUser`, `ExpertMatchScore`).

### ✅ Faz 3: PostgreSQL ACID Geçişi ve Hata Koruma Kalkanı (Tamamlandı)
- [x] PostgreSQL 16 veritabanı haritası ve `pgx/v5` harmanlamalı verim havuzu.
- [x] Atomik transaction (`BeginTx`) korumalı Token/MMR ödül transferleri ve liderlik kaydı.
- [x] "Graceful Fallback to In-Memory": Veritabanı kesintisinde sunucu dökülmez, anında In-Memory bellekle çalışmaya sürer!

### ✅ Faz 4: Canlı Rekabetçi Odalar, Sandbox Çalıştırıcı & Frictionless CLI Akışı (Tamamlandı)
- [x] **Canlı Ortak İnceleme Odası:** React arayüzündeki çift programlama odası ile anlık eşgüdümlü düzenleme.
- [x] **Zero-Leak Sandbox Engine:** 5-10 saniye zaman sınırlı dil çalıştırıcı (Go, Rust, Py, JS) ve **log çıktısından şifre sızmasını önleyen Anonymizer Log Shield Kalkanı!**
- [x] **Frictionless CLI Akışı (`elocode fix <file> --apply`):** Terminalden kopmadan Arenadaki onaylı cevabı gözetleyip bilgisayardaki dosyayı doğrudan yamayan kusursuz otonom yapı.
- [x] **Sezonlar & Süper Havuz:** Sezon başı %25 yumuşak MMR kalibrasyonu (`CalibrateSeasonElo`) ve 2000+ puanlı Legend şampiyonlara 1.5x Süper Ödül katsayısı.

---

### ✅ Faz 5: Önceki fazların düzeltilmesi ve yeni arayüz (Tamamlandı)
- [x] **Gizlilik:** `password := "..."`, JSON içindeki şifreler, `localhost` bağlantıları, test yanındaki anahtarlar ve EC/OpenSSH anahtarları artık maskeleniyor. Maskeleme servisi kapalıysa soru hiç paylaşılmıyor.
- [x] **Güvenlik:** Kod çalıştırma giriş istiyor ve varsayılan olarak kapalı. JWT anahtarı koddan çıkarıldı. WebSocket kimliği token'dan geliyor. E-postalar başkalarına gösterilmiyor.
- [x] **Puan ve jeton:** PostgreSQL'de Elo artık gerçekten güncelleniyor, aynı bakiye iki kez harcanamıyor, eksi ödül ve tekrarlı oy engellendi. İki depo da aynı kuralları (`rules.go`) ve aynı testleri kullanıyor.
- [x] **Eşleştirme:** Uzman, soru çözülünce boşa çıkıyor. Tarayıcısını kapatana soru gitmiyor. Sunucu yeniden başlayınca açık sorular kuyruğa dönüyor.
- [x] **CLI:** `fix --apply` yalnızca onaylanan çözümü uyguluyor, maskeli adları geri çeviriyor ve yedek alıyor.
- [x] **Arayüz:** Açık/koyu tema, renkli ve satır numaralı kod, telefon düzeni, tek dil (İngilizce), hata mesajları.
- [x] Backend ve CLI için ilk testler.

### ✅ Faz 6: Güçlü maskeleme (Tamamlandı)
- [x] Düzenli ifadeler yerine 8 dilin gerçek sözdizimi ağacı (tree-sitter) okunuyor.
- [x] Parametreler, alanlar, enum değerleri, kendi paketlerin, import yolları ve başka dosyalardan gelen adlar da maskeleniyor. Kütüphane adları okunur kalıyor.
- [x] Aynı adlar metinlerde, yorumlarda, JSON anahtarlarında, başlıkta ve açıklamada da değişiyor.
- [x] Kime ait olduğu anlaşılamayan adlar önizlemede listeleniyor. Tek tıkla ya da CLI'da `--hide` / `--keep` ile gizlenip gösterilebiliyor. Önizleme görülmeden soru gönderilemiyor.
- [x] Çok derin ya da bozuk kod servisi çökertemiyor; okunamayan kod paylaşılmıyor.

---

### ✅ Faz 7: Pazara göre yeniden konumlama (Tamamlandı)
Neden: Herkese açık soru-cevap siteleri çöktü (Stack Overflow ayda yaklaşık 1.000 yeni soruya indi), yapay zekâya kod sızdırma kaygısı ise büyüyor.
- [x] `elocode-mask`: sunucusuz ve hesapsız yerel araç (`mask`, `restore`, `learn`, `names`).
- [x] Cevabı kendi adlarına geri çevirme, web'de tarayıcının içinde.
- [x] Bir projenin bütün dosyalarında aynı ad haritası.
- [x] Yalnızca seçilen kelimeleri gizleyen mod.
- [x] Rust makrolarında anahtar kelimelerin yeniden adlandırılması düzeltildi, Go ve Rust standart kütüphane listeleri genişletildi. Derlenen Rust kütüphaneleri 11/24'ten 21/24'e, Go paketleri 128/144'ten 133/144'e çıktı.
- [x] Giriş ve kayıt için dakikada 10 deneme sınırı, maskeleme ve kod çalıştırma için de sınır.
- [x] Her push'ta otomatik testler: üç işletim sisteminde maskeleme, PostgreSQL ile depolama, web ve Docker kurulumu. `elocode-mask` programları da burada hazırlanıyor.
- [x] Başka Windows bilgisayarlarda derlemeyi bozan sabit Visual Studio yolları kaldırıldı.

---

## 🧭 Sıradaki adım
1. **Talebi doğrula (kod yazmadan önce):** Kodunu yapay zekâya vermesi kısıtlı 10-15 geliştiriciyle görüş. En az 5'i aracı ikinci hafta da kullanmıyorsa yönü yeniden düşün.
2. **Claude Code koruması:** Kopyala-yapıştır yerine, aracın okuduğu dosyaları hook ile maskeleyip düzenlemeleri geri çevirmek. En yakın rakibin (Veilio) kendi ölçümüne göre yalnızca MCP ya da CLI sunmak yetmiyor: proje adları 96 oturumun 93-95'inde modele ulaşmış.
3. **Cevap kalitesi ölçümü:** Aynı soruları maskesiz, hafif ve tam maskeli sorup sonuçları karşılaştırmak. Ürünün en büyük riski bu.
4. **Kolay kurulum:** Programlar şu an yalnızca CI sayfasından, GitHub girişiyle indiriliyor. İlk sürüm etiketiyle birlikte Releases sayfasına konmalı.
5. **Python, Java, TypeScript, C ve C++ için** aynı derleme ölçümü.

### İnsana sorma bölümü yabancılara açılacaksa
- **Konteynerli sandbox:** Kod şu an sunucunun kullanıcısıyla çalışıyor. Ağ erişimi olmayan, bellek sınırlı konteynerlere taşınmadan yabancılara açılmamalı.
- **Dağıtım:** HTTPS ve veritabanı yedekleri.
- Karar bekleyenler: sezon sıfırlaması ne zaman çalışacak, süper havuz çarpanı (1.5x) hangi jetonlardan karşılanacak (yoktan jeton üretirse iki hesap arasında sınırsız kazanç sağlar).
