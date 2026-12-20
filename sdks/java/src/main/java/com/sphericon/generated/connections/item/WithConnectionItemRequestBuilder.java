package com.sphericon.generated.connections.item;

import com.microsoft.kiota.BaseRequestBuilder;
import com.microsoft.kiota.BaseRequestConfiguration;
import com.microsoft.kiota.HttpMethod;
import com.microsoft.kiota.RequestAdapter;
import com.microsoft.kiota.RequestInformation;
import com.microsoft.kiota.RequestOption;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParsableFactory;
import com.sphericon.generated.connections.item.check.CheckRequestBuilder;
import com.sphericon.generated.connections.item.dependencies.DependenciesRequestBuilder;
import com.sphericon.generated.connections.item.orderevents.OrderEventsRequestBuilder;
import com.sphericon.generated.connections.item.orderimport.OrderImportRequestBuilder;
import com.sphericon.generated.connections.item.previewcustomerimport.PreviewCustomerImportRequestBuilder;
import com.sphericon.generated.connections.item.revokeoauth.RevokeOauthRequestBuilder;
import com.sphericon.generated.connections.item.runcustomerimport.RunCustomerImportRequestBuilder;
import com.sphericon.generated.connections.item.senderoptions.SenderOptionsRequestBuilder;
import com.sphericon.generated.connections.item.setcustomerimport.SetCustomerImportRequestBuilder;
import com.sphericon.generated.connections.item.setordersubscription.SetOrderSubscriptionRequestBuilder;
import com.sphericon.generated.connections.item.setpause.SetPauseRequestBuilder;
import com.sphericon.generated.models.ConnectionResource;
import com.sphericon.generated.models.ProblemDetails;
import com.sphericon.generated.models.UpdateConnectionInput;
import java.util.Collection;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Builds and executes requests for operations under /connections/{connectionId}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WithConnectionItemRequestBuilder extends BaseRequestBuilder {
    /**
     * The check property
     * @return a {@link CheckRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public CheckRequestBuilder check() {
        return new CheckRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The dependencies property
     * @return a {@link DependenciesRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public DependenciesRequestBuilder dependencies() {
        return new DependenciesRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The orderEvents property
     * @return a {@link OrderEventsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public OrderEventsRequestBuilder orderEvents() {
        return new OrderEventsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The orderImport property
     * @return a {@link OrderImportRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public OrderImportRequestBuilder orderImport() {
        return new OrderImportRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The previewCustomerImport property
     * @return a {@link PreviewCustomerImportRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public PreviewCustomerImportRequestBuilder previewCustomerImport() {
        return new PreviewCustomerImportRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The revokeOauth property
     * @return a {@link RevokeOauthRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public RevokeOauthRequestBuilder revokeOauth() {
        return new RevokeOauthRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The runCustomerImport property
     * @return a {@link RunCustomerImportRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public RunCustomerImportRequestBuilder runCustomerImport() {
        return new RunCustomerImportRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The senderOptions property
     * @return a {@link SenderOptionsRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SenderOptionsRequestBuilder senderOptions() {
        return new SenderOptionsRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The setCustomerImport property
     * @return a {@link SetCustomerImportRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SetCustomerImportRequestBuilder setCustomerImport() {
        return new SetCustomerImportRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The setOrderSubscription property
     * @return a {@link SetOrderSubscriptionRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SetOrderSubscriptionRequestBuilder setOrderSubscription() {
        return new SetOrderSubscriptionRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * The setPause property
     * @return a {@link SetPauseRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public SetPauseRequestBuilder setPause() {
        return new SetPauseRequestBuilder(pathParameters, requestAdapter);
    }
    /**
     * Instantiates a new {@link WithConnectionItemRequestBuilder} and sets the default values.
     * @param pathParameters Path parameters for the request
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithConnectionItemRequestBuilder(@jakarta.annotation.Nonnull final HashMap<String, Object> pathParameters, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/connections/{connectionId}", pathParameters);
    }
    /**
     * Instantiates a new {@link WithConnectionItemRequestBuilder} and sets the default values.
     * @param rawUrl The raw URL to use for the request builder.
     * @param requestAdapter The request adapter to use to execute the requests.
     */
    public WithConnectionItemRequestBuilder(@jakarta.annotation.Nonnull final String rawUrl, @jakarta.annotation.Nonnull final RequestAdapter requestAdapter) {
        super(requestAdapter, "{+baseurl}/connections/{connectionId}", rawUrl);
    }
    /**
     * Remove an unused Connection and its authorization.
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void delete() {
        delete(null);
    }
    /**
     * Remove an unused Connection and its authorization.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    public void delete(@jakarta.annotation.Nullable final java.util.function.Consumer<DeleteRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toDeleteRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        this.requestAdapter.sendPrimitive(requestInfo, errorMapping, Void.class);
    }
    /**
     * Read a Connection&apos;s metadata.
     * @return a {@link ConnectionResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ConnectionResource get() {
        return get(null);
    }
    /**
     * Read a Connection&apos;s metadata.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link ConnectionResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ConnectionResource get(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = toGetRequestInformation(requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, ConnectionResource::createFromDiscriminatorValue);
    }
    /**
     * Update a Connection. New credentials are checked with the Provider like a new account&apos;s: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
     * @param body Update the Connection&apos;s name. Supplied settings are verified for the same Provider account before saving.
     * @return a {@link ConnectionResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ConnectionResource put(@jakarta.annotation.Nonnull final UpdateConnectionInput body) {
        return put(body, null);
    }
    /**
     * Update a Connection. New credentials are checked with the Provider like a new account&apos;s: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
     * @param body Update the Connection&apos;s name. Supplied settings are verified for the same Provider account before saving.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link ConnectionResource}
     * @throws ProblemDetails When receiving a 4XX or 5XX status code
     */
    @jakarta.annotation.Nullable
    public ConnectionResource put(@jakarta.annotation.Nonnull final UpdateConnectionInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PutRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = toPutRequestInformation(body, requestConfiguration);
        final HashMap<String, ParsableFactory<? extends Parsable>> errorMapping = new HashMap<String, ParsableFactory<? extends Parsable>>();
        errorMapping.put("XXX", ProblemDetails::createFromDiscriminatorValue);
        return this.requestAdapter.send(requestInfo, errorMapping, ConnectionResource::createFromDiscriminatorValue);
    }
    /**
     * Remove an unused Connection and its authorization.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toDeleteRequestInformation() {
        return toDeleteRequestInformation(null);
    }
    /**
     * Remove an unused Connection and its authorization.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toDeleteRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<DeleteRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.DELETE, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, DeleteRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/problem+json");
        return requestInfo;
    }
    /**
     * Read a Connection&apos;s metadata.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation() {
        return toGetRequestInformation(null);
    }
    /**
     * Read a Connection&apos;s metadata.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toGetRequestInformation(@jakarta.annotation.Nullable final java.util.function.Consumer<GetRequestConfiguration> requestConfiguration) {
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.GET, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, GetRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        return requestInfo;
    }
    /**
     * Update a Connection. New credentials are checked with the Provider like a new account&apos;s: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
     * @param body Update the Connection&apos;s name. Supplied settings are verified for the same Provider account before saving.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPutRequestInformation(@jakarta.annotation.Nonnull final UpdateConnectionInput body) {
        return toPutRequestInformation(body, null);
    }
    /**
     * Update a Connection. New credentials are checked with the Provider like a new account&apos;s: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
     * @param body Update the Connection&apos;s name. Supplied settings are verified for the same Provider account before saving.
     * @param requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return a {@link RequestInformation}
     */
    @jakarta.annotation.Nonnull
    public RequestInformation toPutRequestInformation(@jakarta.annotation.Nonnull final UpdateConnectionInput body, @jakarta.annotation.Nullable final java.util.function.Consumer<PutRequestConfiguration> requestConfiguration) {
        Objects.requireNonNull(body);
        final RequestInformation requestInfo = new RequestInformation(HttpMethod.PUT, urlTemplate, pathParameters);
        requestInfo.configure(requestConfiguration, PutRequestConfiguration::new);
        requestInfo.headers.tryAdd("Accept", "application/json");
        requestInfo.setContentFromParsable(requestAdapter, "application/json", body);
        return requestInfo;
    }
    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param rawUrl The raw URL to use for the request builder.
     * @return a {@link WithConnectionItemRequestBuilder}
     */
    @jakarta.annotation.Nonnull
    public WithConnectionItemRequestBuilder withUrl(@jakarta.annotation.Nonnull final String rawUrl) {
        Objects.requireNonNull(rawUrl);
        return new WithConnectionItemRequestBuilder(rawUrl, requestAdapter);
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class DeleteRequestConfiguration extends BaseRequestConfiguration {
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class GetRequestConfiguration extends BaseRequestConfiguration {
    }
    /**
     * Configuration for the request such as headers, query parameters, and middleware options.
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public class PutRequestConfiguration extends BaseRequestConfiguration {
    }
}
