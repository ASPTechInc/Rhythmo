package com.rhythmo.app.controller;

import org.springframework.boot.webmvc.error.ErrorController;
import org.springframework.stereotype.Controller;
import org.springframework.web.bind.annotation.RequestMapping;

import jakarta.servlet.RequestDispatcher;
import jakarta.servlet.http.HttpServletRequest;

/** Chooses the page to show when something other than the REST API fails. */
@Controller
public class ErrorHandlerController implements ErrorController {

    @RequestMapping("/error")
    public String handleError(HttpServletRequest request) {
        Object status = request.getAttribute(RequestDispatcher.ERROR_STATUS_CODE);

        // There is no status when someone opens /error directly
        if (status != null) {
            int statusCode = Integer.parseInt(status.toString());
            if (statusCode == 404)
                return "error-404";
            else if (statusCode == 500)
                return "error-500";
        }

        return "error"; // maps to templates/error.html
    }
}
