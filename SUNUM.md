# EloCode: kodunu göstermeden yardım al

**Hazırlayan:** Eray Çiçek | **Tarih:** Aralık 2026 | **Durum:** Çalışan prototip, henüz herkese açık yayında değil

---

## Slayt 1: Sorun

Zor bir hatada takılan geliştiricinin iki seçeneği var, ikisi de eksik:

1. **Depoyu paylaşmak (GitHub, GitLab):** İnceleyen her şeyi görür. Şirket kodunda buna çoğu zaman izin yoktur.
2. **Bir parça yapıştırmak (Stack Overflow, Reddit):** Şifreler ve şirket adları elle temizlenir, bir şey kolayca gözden kaçar.

**EloCode** kodu paylaşmadan önce gizli bilgileri ve adları maskeler, sonra soruyu o dilde puanı uygun olan bir uzmana yönlendirir.

---

## Slayt 2: Nasıl çalışıyor?

```mermaid
flowchart LR
    A[Geliştirici<br/>web veya CLI] -->|kod| B[Go API]
    B -->|maskele| C[Rust anonimleştirici]
    C -->|maskeli kod| B
    B -->|eşleştir ve bildir| D[Uzman]
    D -->|çözüm| B
    B -->|onaylanan çözüm| A
    B --- E[(PostgreSQL)]
```

1. Geliştirici kodu gönderir ve başkalarının ne göreceğini önce kendisi görür.
2. Çevrimiçi uzmanlardan o dilde puanı en uygun olana bildirim gider.
3. Kabul edilen çözüm uzmana ödül ve puan kazandırır.

---

## Slayt 3: Gizlilik

* **Gizli bilgiler:** API anahtarları, şifreler, bağlantı adresleri, özel anahtarlar, JWT'ler, IP ve e-posta adresleri silinir.
* **Adlar:** Kodun sözdizimi ağacı okunur. Dile ya da bilinen bir kütüphaneye ait olmayan her ad maskelenir: `refundOrder` yerine `func_1`.
* **Kod çalışır kalır:** Kütüphane çağrıları ve yapı değişmez. Maskeli örnek programlar Go, Rust, Python, TypeScript, C ve C++ ile çalıştırılıp denendi.
* **Son söz kullanıcının:** Emin olunamayan adlar listelenir, tek tıkla gizlenir ya da gösterilir.

Desteklenen diller: Go, Rust, Python, JavaScript, TypeScript, C, C++, Java.

---

## Slayt 4: Puan ve eşleştirme

* Her dil için ayrı bir Elo puanı vardır. Zor soru çözmek daha çok kazandırır.
* Zorluğu soran kişi değil, sistem belirler.
* Aynı iki kişi arasında tekrarlanan kazançlar giderek azalır, böylece puan şişirmek zorlaşır.
* Bir soruya herkes yalnızca bir oy verebilir, kendi cevabına oy veremez.

---

## Slayt 5: Birlikte çözmek

* **Ortak düzenleyici:** Soru sayfasındaki herkes maskeli kodu aynı anda düzenleyebilir.
* **Komut satırı:** Çözüm, terminalden çıkmadan dosyaya uygulanır.
  ```bash
  elocode fix server.py --bounty 100 --apply
  ```
  Yalnızca onaylanan çözüm uygulanır, maskeli adlar geri çevrilir ve dosyanın yedeği alınır.

---

## Slayt 6: Bugünkü sınırlar

* Kod çalıştırma özelliği konteynersizdir, bu yüzden varsayılan olarak kapalıdır.
* Türü kodda görünmeyen değerlerin metot adları otomatik gizlenmez, önizlemede listelenir.
* Giriş denemelerine sınır, otomatik test ve yayın altyapısı henüz yoktur.

---

## Slayt 7: Sırada ne var?

1. Kodu yalıtılmış konteynerlerde çalıştırmak
2. Her gönderimde otomatik test, giriş sınırı ve yayın kurulumu
3. Sezonlar ve yüksek puanlılar için özel ödüller
4. Yapay zekâ destekli kod hakemi

Ayrıntılar: [implementation_plan.md](implementation_plan.md)
