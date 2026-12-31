/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.model;

import java.util.List;

/** The backup file that the web application, website and CLI export. docs/md/backup-format.md describes it. */
public record HabitBackup(Integer version, Object encryption, List<HabitRequest> habits) {

    public static final int VERSION = 1;
}
