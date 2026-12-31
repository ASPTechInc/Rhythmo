/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.model;

/** How many habits an import added and how many it skipped because their name already exists. */
public record ImportResult(int imported, int skipped) {
}
