const express = require("express");
const axios = require("axios");
const { tryCatch } = require("bullmq");
// const { Queue } = require('bullmq');
// const Redis = require('ioredis')

const app = express();
app.use(express.json());

// sync HTTP call to GO order service

app.post("/create-user-order", async (req, res) => {
  const { userId, product } = req.body;
  try {
    const orderResponse = await axios.post("http://localhost:5001/orders", {
      userId,
      product,
    });
    res.json({
        message: "order created",
        orferData: orderResponse.data
    })
  } catch (error) {
    console.error(error)
    res.status(500).json({ error: 'failed to process the order'})
  }
});

app.listen(5000,()=> console.log("User service running on port 5000"))
