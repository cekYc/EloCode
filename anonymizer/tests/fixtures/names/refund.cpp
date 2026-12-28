#include <vector>
#include <iostream>
#include "acme/ledger.hpp"
using namespace std;
using RefundIds = std::vector<int>;

namespace acme::billing {
template<typename Item, size_t PoolSize = 1024>
class RefundPool : public LedgerBase<Item> {
    alignas(Item) char slots_[PoolSize * sizeof(Item)];
    size_t used_slots = 0;
public:
    explicit RefundPool(int first_slot) : used_slots(first_slot) {}
    ~RefundPool() { drain(); }
    Item* take_slot(const Merchant& shop) const { return static_cast<Item*>(nullptr); }
    void drain();
};
template<typename Item, size_t PoolSize>
void RefundPool<Item, PoolSize>::drain() {
    auto [amount_due, merchant] = next_refund();
    for (const auto& refund : pending_refunds) { refund.settle(amount_due); }
    auto scale = [this, &merchant](int cents) { return cents * merchant.size(); };
    try { acme::log(RefundState::Settled); } catch (const LedgerError& problem) { std::cout << problem.what() << endl; }
}
}
