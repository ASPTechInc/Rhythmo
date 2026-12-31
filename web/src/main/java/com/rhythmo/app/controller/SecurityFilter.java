/*
 Rhythmo — Build better habits with rhythm
 https://github.com/ASPTechInc/Rhythmo

 See LICENSE for copyright details.
*/

package com.rhythmo.app.controller;

import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.io.IOException;
import java.util.List;
import java.util.Locale;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Component;
import org.springframework.web.filter.OncePerRequestFilter;

/**
 * Protects the web application from other websites that are open in the same browser.
 *
 * <p>Such a site can point its domain name at this computer (DNS rebinding) and the browser
 * would then let it read and change habits. The Host header still holds the site's name, so names
 * that could belong to a public website are refused unless they are in ALLOWED_HOSTS.
 */
@Component
public class SecurityFilter extends OncePerRequestFilter {

    // Endings that nobody can register on the internet
    private static final List<String> PRIVATE_ENDINGS = List.of(".local", ".localhost", ".lan", ".internal", ".home.arpa");

    private final List<String> allowedHosts;

    public SecurityFilter(@Value("${rhythmo.allowed-hosts:}") List<String> allowedHosts) {
        this.allowedHosts = allowedHosts.stream().map(host -> host.strip().toLowerCase(Locale.ROOT)).toList();
    }

    @Override
    protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response, FilterChain chain)
            throws ServletException, IOException {
        response.setHeader("X-Content-Type-Options", "nosniff");
        response.setHeader("Referrer-Policy", "no-referrer");
        // Other sites cannot show Rhythmo in a frame and trick someone into clicking on it
        response.setHeader("X-Frame-Options", "DENY");

        if (!isAllowed(request.getServerName())) {
            response.setStatus(HttpServletResponse.SC_FORBIDDEN);
            response.setContentType("text/plain;charset=UTF-8");
            response.getWriter().println("Rhythmo does not accept this address. Add it to ALLOWED_HOSTS to allow it.");
            return;
        }
        chain.doFilter(request, response);
    }

    boolean isAllowed(String name) {
        String host = name.toLowerCase(Locale.ROOT);
        return host.matches("[0-9.]+") || host.contains(":") // IPv4 and IPv6 addresses
                || !host.contains(".") // localhost, a computer's name or a Docker service
                || PRIVATE_ENDINGS.stream().anyMatch(host::endsWith)
                || allowedHosts.contains(host);
    }
}
