import os

class Database:
    def __init__(self):
        self.conn_str = "DefaultEndpointsProtocol=https;AccountName=prodaccount;AccountKey=abc123xyz;"
        self.ip = "172.16.0.5"

    def get_data(self):
        # API fetch
        return []
