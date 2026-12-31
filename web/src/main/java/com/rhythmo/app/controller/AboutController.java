/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.controller;

import org.springframework.core.io.ClassPathResource;
import org.springframework.core.io.Resource;
import org.springframework.http.MediaType;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

/** What the settings window shows about Rhythmo. The other documents are plain files in static/about. */
@RestController
public class AboutController {

    public record About(String version) {
    }

    /** The version that was built or "development" when the application is not run from a .jar file. */
    static String version() {
        String version = AboutController.class.getPackage().getImplementationVersion();
        return version == null ? "development" : version;
    }

    /** The website has a file at this address, so the settings window works the same way in both. */
    @GetMapping("/about/version.json")
    public About about() {
        return new About(version());
    }

    /** LICENSE has no file extension, so browsers would not know that it is text. */
    @GetMapping(path = "/about/LICENSE.txt", produces = MediaType.TEXT_PLAIN_VALUE + ";charset=UTF-8")
    public Resource licence() {
        return new ClassPathResource("static/about/LICENSE");
    }
}
