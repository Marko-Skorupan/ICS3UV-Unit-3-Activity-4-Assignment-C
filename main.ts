/**
 * @author Marko Skorupan
 * @version 1.0.0
 * @date 2025-11-23
 * @fileoverview "Ask the user for their name, age, and student status (true/false)"
 */

let nameInput = prompt("Enter your name: ");
let ageInput = prompt("Enter your age: ");
let studentInput = prompt("Are you a student? (true/false)");

let names = nameInput
let age = Number(ageInput);
let student = (studentInput == "true");

if (student && age >= 13 && age <= 19) {
  console.log("Student " + names + " is a teenager.");
}else if (student && age >= 5 && age <= 12) {
  console.log("Student " + names + " is a child.");
}else if (!student && age >= 20 && age <= 30) {
  console.log(names + " is a young adult.");
} else {
  console.log(names + " is in a different life stage.");
}

console.log("\nDone.")