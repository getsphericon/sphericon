package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * An Action that POSTs a JSON body to a URL (ADR 0039). Its URL, header values and signing secretare secrets: never read back.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class HttpAction implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link HttpAction} and sets the default values.
     */
    public HttpAction() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link HttpAction}
     */
    @jakarta.annotation.Nonnull
    public static HttpAction createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new HttpAction();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the body property value. Liquid JSON request body: Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getBody() {
        return this.backingStore.get("body");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("body", (n) -> { this.setBody(n.getStringValue()); });
        deserializerMap.put("hasSecret", (n) -> { this.setHasSecret(n.getBooleanValue()); });
        deserializerMap.put("headers", (n) -> { this.setHeaders(n.getCollectionOfObjectValues(AutomationHttpHeader::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(HttpActionType::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the hasSecret property value. Whether a signing secret is stored
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getHasSecret() {
        return this.backingStore.get("hasSecret");
    }
    /**
     * Gets the headers property value. The request headers, only the names are returned
     * @return a {@link java.util.List<AutomationHttpHeader>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationHttpHeader> getHeaders() {
        return this.backingStore.get("headers");
    }
    /**
     * Gets the id property value. Action id. Send it back on edit so the Action keeps its secrets.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link HttpActionType}
     */
    @jakarta.annotation.Nullable
    public HttpActionType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("body", this.getBody());
        writer.writeBooleanValue("hasSecret", this.getHasSecret());
        writer.writeCollectionOfObjectValues("headers", this.getHeaders());
        writer.writeStringValue("id", this.getId());
        writer.writeEnumValue("type", this.getType());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the body property value. Liquid JSON request body: Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped
     * @param value Value to set for the body property.
     */
    public void setBody(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("body", value);
    }
    /**
     * Sets the hasSecret property value. Whether a signing secret is stored
     * @param value Value to set for the hasSecret property.
     */
    public void setHasSecret(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("hasSecret", value);
    }
    /**
     * Sets the headers property value. The request headers, only the names are returned
     * @param value Value to set for the headers property.
     */
    public void setHeaders(@jakarta.annotation.Nullable final java.util.List<AutomationHttpHeader> value) {
        this.backingStore.set("headers", value);
    }
    /**
     * Sets the id property value. Action id. Send it back on edit so the Action keeps its secrets.
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final HttpActionType value) {
        this.backingStore.set("type", value);
    }
}
