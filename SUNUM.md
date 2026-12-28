# EloCode: paylaşamadığın kodda yapay zekâ kullan

**Hazırlayan:** Eray Çiçek | **Tarih:** Aralık 2026 | **Durum:** Çalışan prototip, henüz herkese açık yayında değil

---

## Slayt 1: Sorun

Geliştiriciler artık takıldıklarında yapay zekâya soruyor. Şirket kodunda bu bir sızıntı demek:

* Yapay zekâ araçlarına en çok gönderilen veri türü **kaynak kod** (Verizon DBIR 2026, aktaran The Register).
* Yapay zekâyı iş bilgisayarında kullananların **%67'si** kişisel hesabını kullanıyor (aynı rapor).
* Geliştiricilerin **%57'si** hassas verinin açığa çıkmasından endişeli (Sonar, 2026).

Elle temizlemek yavaş, bir şey de kolayca gözden kaçıyor.

---

## Slayt 2: Çözüm

```mermaid
flowchart LR
    A[Kodun] -->|maskele| B[Maskeli kod]
    B --> C[Herhangi bir yapay zekâ]
    C -->|cevap| D[geri çevir]
    D --> E[Cevap, kendi adlarınla]
```

```bash
elocode-mask mask refund.go --note --copy
elocode-mask restore --paste
```

Yerel araç sunucu, hesap ya da ağ bağlantısı kullanmaz. Aynı adımlar web arayüzünde de var.

---

## Slayt 3: Farkımız

Kod **sözdizimi ağacıyla** okunuyor. Kütüphane adları okunur kalıyor, bu yüzden maskeli kod çoğunlukla hâlâ derleniyor:

| Gerçek açık kaynak kod | Maskelendikten sonra derlenen |
| --- | --- |
| 144 Go paketi | 133 (%92) |
| 24 Rust kütüphanesi | 21 (%88) |
| Kendi backend'imiz, 26 dosya birlikte | tamamı |

İncelediğimiz rakipler bu konuda bir ölçüm yayınlamıyor.

---

## Slayt 4: İki mod

* **Bütün adlarım:** İş mantığı da gizli kalmalıysa. Yapay zekânın cevabı daha az isabetli olabilir.
* **Yalnızca seçtiğim kelimeler:** `refundAcmeOrder` yerine `refundOrg1Order`. Yapay zekâ kodu daha iyi anlar.

Araştırmalar, bütün adlar değişince modellerin kodu daha az anladığını gösteriyor. Bu yüzden seçim kullanıcıda.

---

## Slayt 5: Yapay zekâ da takılırsa

Maskeli kod, o dilde puanı uygun olan çevrimiçi bir geliştiriciye sorulabilir. Kabul edilen çözüm ödül ve puan kazandırır. Bu bölüm artık ana ürün değil, tamamlayıcı: herkese açık soru-cevap siteleri hızla küçülüyor.

---

## Slayt 6: Bugünkü sınırlar

* Kodun yapısı aynı kalır, kodu bilen biri tanıyabilir. Maskeleme tam anonimlik değildir.
* Claude Code ya da Cursor gibi dosyaları kendi okuyan araçları henüz korumuyor.
* Go ve Rust dışındaki diller yalnızca küçük örneklerle denendi.

---

## Slayt 7: Sırada ne var?

1. Talebi 10-15 geliştiriciyle görüşerek doğrulamak
2. Claude Code için otomatik koruma
3. Cevap kalitesini maskeli ve maskesiz ölçmek

Ayrıntılar: [implementation_plan.md](implementation_plan.md)
