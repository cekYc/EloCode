package com.acme.billing;

import java.util.*;
import com.acme.core.LedgerClient;
import static org.junit.Assert.assertEquals;
import org.springframework.stereotype.Service;

@Service
public class RefundService<T extends Merchant> extends BaseService implements Comparable<RefundService<T>> {
    private static final int ACME_LIMIT = 3;
    private final Map<String, Merchant> merchants = new HashMap<>();
    private final LedgerClient ledger;

    enum RefundState { WAITING, SETTLED }

    public RefundService(LedgerClient ledger) { this.ledger = ledger; }

    @Override
    public int compareTo(RefundService<T> that) { return 0; }

    @Override
    protected void onSettled(String merchantCode, int... retryBudgets) throws LedgerException {
        for (Merchant merchant : merchants.values()) {
            total += merchant.getAmountDue();
            ledger.recordRefund(merchant, RefundState.SETTLED);
        }
        merchants.forEach((code, shop) -> shop.payOut(code));
        List<Merchant> sorted = new ArrayList<>(merchants.values());
        sorted.sort(Comparator.comparing(Merchant::getAmountDue));
        try (Session acmeSession = openSession()) { acmeSession.run(); } catch (LedgerException | RuntimeException problem) { log.error("chargeback for {}", merchantCode, problem); }
        if (sorted.size() > ACME_LIMIT && merchants.get("x") instanceof Merchant found) { found.block(); }
    }
}
