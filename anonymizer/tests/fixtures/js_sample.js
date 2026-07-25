const express = require('express');

class ApiClient {
    constructor() {
        this.token = "xoxb-1234567890-abcdefg";
    }
    
    async fetchData() {
        return { data: true };
    }
}
