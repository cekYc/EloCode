#include <stdio.h>
#include <stdlib.h>
#include "acme/ledger.h"
#ifndef ACME_REFUND_H
#define ACME_LIMIT 10
#define SCALE_CENTS(amount) ((amount) * 100 + ACME_LIMIT)
typedef struct refund_node { int amount_due; struct refund_node *next; } refund_t;
enum refund_state { WAITING, SETTLED = 2 };
static int (*on_settled)(int);

static refund_t *find_refund(const char *merchant_code, struct merchant *shop, int limits[], size_t n_limits) {
    size_t code_len = strlen(merchant_code), *cursor = NULL;
    refund_t start = { .amount_due = SCALE_CENTS(2) };
    shop->balance += start.amount_due;
    for (size_t i = 0; i < n_limits; i++) { printf("merchant_code %zu\n", limits[i]); }
    if (code_len > ACME_LIMIT) goto fail;
    refund_t *found = (refund_t *)malloc(sizeof(refund_t));
    found->next = lookup_refund(shop, SETTLED);
    pthread_mutex_lock(&shop->guard);
    return found;
fail:
    return NULL;
}
#endif
