package com.sphericon.generated.contacts.item.confirmationrequests;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.models.ConfirmationRequestResult;
import com.sphericon.generated.models.ProblemDetails;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /contacts/{contactId}/confirmation-requests
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConfirmationRequestsRequestBuilder extends BaseRequestBuilder {
    /**
     * Instantiates a new {@link ConfirmationRequestsRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ConfirmationRequestsRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/contacts/{contactId}/confirmation-requests", pathParameters);
    }
    /**
     * Instantiates a new {@link ConfirmationRequestsRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public ConfirmationRequestsRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/contacts/{contactId}/confirmation-requests", rawUrl);
    }
    /**
     * Ask for a double opt-in confirmation email to the contact&apos;s email address (ADR 0013): it issent by a job through the Workspace&apos;s confirmation email, whose link records a Confirmation withprovenance `double_opt_in` when the person presses Confirm. An address that already holds aConfirmation gets no mail and the outcome is `alreadyConfirmed`; the answer is a 200 either way, with the outcome `sent` when the email is on its way. 409 `confirmation_email_required`while the Workspace has no confirmation email set up; 409 when the address opted out ofeverything or is suppressed, naming which: soliciting a person who left is itself a violation,and only the person returns, through a form or the Preference page. 400 when the contact has noemail address. At most 3 confirmation emails reach an address in 24 hours, whoever asks: afourth is a 429 with `Retry-After`, and so is one past the higher cap the Instance keeps for anaddress across all its Workspaces. It works whether or not the Workspace requires confirmedopt-in. Send-class: needs the confirmations:send scope, and mcp:send over MCP.
     * @return a {@link ConfirmationRequestResult}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ConfirmationRequestResult post() {
        return post(null);
    }
    /**
     * Ask for a double opt-in confirmation email to the contact&apos;s email address (ADR 0013): it issent by a job through the Workspace&apos;s confirmation email, whose link records a Confirmation withprovenance `double_opt_in` when the person presses Confirm. An address that already holds aConfirmation gets no mail and the outcome is `alreadyConfirmed`; the answer is a 200 either way, with the outcome `sent` when the email is on its way. 409 `confirmation_email_required`while the Workspace has no confirmation email set up; 409 when the address opted out ofeverything or is suppressed, naming which: soliciting a person who left is itself a violation,and only the person returns, through a form or the Preference page. 400 when the contact has noemail address. At most 3 confirmation emails reach an address in 24 hours, whoever asks: afourth is a 429 with `Retry-After`, and so is one past the higher cap the Instance keeps for anaddress across all its Workspaces. It works whether or not the Workspace requires confirmedopt-in. Send-class: needs the confirmations:send scope, and mcp:send over MCP.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link ConfirmationRequestResult}
     * @throws ProblemDetails When receiving a 429 status code
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ConfirmationRequestResult post(@jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toPostRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("429", ProblemDetails::createFromDiscriminatorValue);
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, ConfirmationRequestResult::createFromDiscriminatorValue);
    }
    /**
     * Ask for a double opt-in confirmation email to the contact&apos;s email address (ADR 0013): it issent by a job through the Workspace&apos;s confirmation email, whose link records a Confirmation withprovenance `double_opt_in` when the person presses Confirm. An address that already holds aConfirmation gets no mail and the outcome is `alreadyConfirmed`; the answer is a 200 either way, with the outcome `sent` when the email is on its way. 409 `confirmation_email_required`while the Workspace has no confirmation email set up; 409 when the address opted out ofeverything or is suppressed, naming which: soliciting a person who left is itself a violation,and only the person returns, through a form or the Preference page. 400 when the contact has noemail address. At most 3 confirmation emails reach an address in 24 hours, whoever asks: afourth is a 429 with `Retry-After`, and so is one past the higher cap the Instance keeps for anaddress across all its Workspaces. It works whether or not the Workspace requires confirmedopt-in. Send-class: needs the confirmations:send scope, and mcp:send over MCP.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation() {
        return toPostRequestInformation(null);
    }
    /**
     * Ask for a double opt-in confirmation email to the contact&apos;s email address (ADR 0013): it issent by a job through the Workspace&apos;s confirmation email, whose link records a Confirmation withprovenance `double_opt_in` when the person presses Confirm. An address that already holds aConfirmation gets no mail and the outcome is `alreadyConfirmed`; the answer is a 200 either way, with the outcome `sent` when the email is on its way. 409 `confirmation_email_required`while the Workspace has no confirmation email set up; 409 when the address opted out ofeverything or is suppressed, naming which: soliciting a person who left is itself a violation,and only the person returns, through a form or the Preference page. 400 when the contact has noemail address. At most 3 confirmation emails reach an address in 24 hours, whoever asks: afourth is a 429 with `Retry-After`, and so is one past the higher cap the Instance keeps for anaddress across all its Workspaces. It works whether or not the Workspace requires confirmedopt-in. Send-class: needs the confirmations:send scope, and mcp:send over MCP.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPostRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<PostRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.POST, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PostRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link ConfirmationRequestsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public ConfirmationRequestsRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new ConfirmationRequestsRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PostRequestConfiguration extends BaseRequestConfiguration {
    }
}
