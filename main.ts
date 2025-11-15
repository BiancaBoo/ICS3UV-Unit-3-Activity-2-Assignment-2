/**
 * @author Bianca Boo
 * @version 1.0.0
 * @date 2025-11-14
 * @fileoverview This program will convert cents to dollars
 */

//  Input cents
const cents = 324;  // value

//  Calculate cents to dollars
const dollars = Math.floor(cents / 100);
const remainingCents = cents % 100;

//  Display the result
console.log(`That is ${dollars} dollars and ${remainingCents} cents`);