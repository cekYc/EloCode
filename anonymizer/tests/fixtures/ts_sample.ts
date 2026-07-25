import { Component } from 'react';

interface User {
    id: number;
    name: string;
}

export class UserService {
    private db = "mongodb://user:pass@10.0.0.5:27017/prod";
    
    public getUser(id: number): User {
        return { id, name: "Test" };
    }
}
