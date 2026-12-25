package com.sphericon;

import static org.junit.jupiter.api.Assertions.assertEquals;

import com.sphericon.generated.ApiClient;
import java.net.URI;
import org.junit.jupiter.api.Test;

class SphericonTest {
    @Test
    void aClientCallsTheProductionApiUnlessGivenAnAddress() throws Exception {
        assertEquals("https://api.sphericon.app/me", called(Sphericon.connect("token")));
        assertEquals("https://crm.example.com/api/me",
                called(Sphericon.connect("token", URI.create("https://crm.example.com/api/"))));
    }

    private static String called(ApiClient client) throws Exception {
        return client.me().toGetRequestInformation().getUri().toString();
    }
}
