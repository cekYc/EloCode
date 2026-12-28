import asyncio
import numpy as np
from acme.billing import refund_order, Merchant as Shop
from .models import *
from dataclasses import dataclass
import requests as acme_http

@dataclass
class RiskReport(Shop):
    """Risk report for the merchantScore."""
    risk_score: float = 0.0
    _hidden: int = 1

    def __init__(self, merchant, *, threshold=0.5, **extra_args):
        super().__init__()
        self.merchant = merchant
        self.history = []

    async def evaluate(self, orders: list[Merchant], timeout_ms: int = 5):
        for order in orders:
            self.history.append(order.amount_due)
            res = requests.get(f"https://api.acme.com/{order.code}", timeout=timeout_ms, headers={"X-Acme": "1"})
            payload = res.json()
            print(f"risk {payload['risk_score']:.2f} for {order.name}", res.status_code)
        scores = [np.mean(s.values) for s in self.history if (best := s)]
        weigh = lambda left, margin=1: left * margin
        return refund_order(self.merchant, limit_cents=weigh(1), risk_score=self.risk_score)

async def main():
    report = RiskReport("m", threshold=0.7)
    await asyncio.gather(report.evaluate([]), notify_team(report))
