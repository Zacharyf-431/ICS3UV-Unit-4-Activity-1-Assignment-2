/**
 * @author: Zachary Fowler
 * @version: 1.0.0
 * @date: 2025-12-9
 * @fileoverview:This file create a pattern of numbers in a triangle
 */


// INPUT
let rows = Number(prompt("How many rows would you like?")) || "Invalid Input";

// PROCESS
for (let i = 1; i <= Number(rows); i++) {
  let line = "";
  for (let j = 1; j <= i; j++) {
    line += j + " ";
  }
  // OUTPUT
  console.log(line);
}

console.log("\nDone.")