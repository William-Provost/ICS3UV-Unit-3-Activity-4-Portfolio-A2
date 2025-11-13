/**
 * @author William Provost
 * @version 1.0.0
 * @date 2025-11-13
 * @fileoverview This program tells you if you should get gas or continue driving.
 */

let tankCapacity: number = parseFloat(prompt("Tank capacity: ") || "0");
let gaugePercent: number = parseFloat(prompt("Gauge reading: ") || "0");
let kmPerLitre: number = parseFloat(prompt("Km per litre: ") || "0");

let litresRemaining: number = tankCapacity * (gaugePercent / 100);
let maxDistance: number = litresRemaining * kmPerLitre;

if (maxDistance < 200) {
  console.log("Get Gas");
} else {
  console.log("Safe to Proceed");
}

console.log("\nDone.");
