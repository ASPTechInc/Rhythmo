/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.controller;

import org.springframework.context.ApplicationContext;
import org.springframework.stereotype.Controller;
import org.springframework.ui.Model;
import org.springframework.web.bind.annotation.GetMapping;

/** Shows the web page, which then loads the habits through the REST API. */
@Controller
public class HomeController {

    private final boolean updates;

    public HomeController(ApplicationContext context) {
        // UpdateController does not exist when the application is built with NO_UPDATES=1
        this.updates = context.containsBean("updateController");
    }

    @GetMapping("/")
    public String home(Model model) {
        model.addAttribute("updates", updates);
        return "index"; // maps to templates/index.html
    }
}
