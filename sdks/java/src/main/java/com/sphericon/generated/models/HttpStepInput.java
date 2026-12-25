package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
import java.util.UUID;
/**
 * A Step that POSTs a JSON body to a hook URL, as a request writes it. A secret omitted or blank keeps the stored value of the Step with the same id; a URL with another scheme, host or port asks for the header values and the signing secret again.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class HttpStepInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link HttpStepInput} and sets the default values.
     */
    public HttpStepInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link HttpStepInput}
     */
    @jakarta.annotation.Nonnull
    public static HttpStepInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new HttpStepInput();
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
     * Gets the body property value. The Liquid JSON request body: strings JSON-escaped, up to 64 KiB, must render to valid JSON, also with every tag empty
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getBody() {
        return this.backingStore.get("body");
    }
    /**
     * Gets the clearSecret property value. Remove the signing secret on save
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getClearSecret() {
        return this.backingStore.get("clearSecret");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("body", (n) -> { this.setBody(n.getStringValue()); });
        deserializerMap.put("clearSecret", (n) -> { this.setClearSecret(n.getBooleanValue()); });
        deserializerMap.put("headers", (n) -> { this.setHeaders(n.getCollectionOfObjectValues(AutomationHttpHeaderInput::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getUUIDValue()); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("secret", (n) -> { this.setSecret(n.getStringValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(HttpStepInputType::forValue)); });
        deserializerMap.put("url", (n) -> { this.setUrl(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the headers property value. Up to 5 request headers
     * @return a {@link java.util.List<AutomationHttpHeaderInput>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationHttpHeaderInput> getHeaders() {
        return this.backingStore.get("headers");
    }
    /**
     * Gets the id property value. The Step&apos;s id; omitted, the Step is given one. Send the id it was read with so the Step keeps its secrets.
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the name property value. The Step&apos;s name, fixed when it is created: later Steps read the response it kept as`http.&lt;name&gt;` (ADR 0161). A save that renames the Step, or gives it a name another HTTP stepor Wait for event of the Automation holds, in any version, is refused, naming the Step.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the secret property value. Signing secret, a Standard Webhooks key (base64, optionally prefixed `whsec_`): when set, the request is signed with Standard Webhooks. Omitted or blank, an edited Step keeps the stored secret.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSecret() {
        return this.backingStore.get("secret");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link HttpStepInputType}
     */
    @jakarta.annotation.Nullable
    public HttpStepInputType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the url property value. Hook URL to POST to, trimmed. Omitted or blank, an edited Step keeps the stored URL. Up to 2 KiB, http or https.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getUrl() {
        return this.backingStore.get("url");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("body", this.getBody());
        writer.writeBooleanValue("clearSecret", this.getClearSecret());
        writer.writeCollectionOfObjectValues("headers", this.getHeaders());
        writer.writeUUIDValue("id", this.getId());
        writer.writeStringValue("name", this.getName());
        writer.writeStringValue("secret", this.getSecret());
        writer.writeEnumValue("type", this.getType());
        writer.writeStringValue("url", this.getUrl());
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
     * Sets the body property value. The Liquid JSON request body: strings JSON-escaped, up to 64 KiB, must render to valid JSON, also with every tag empty
     * @param value Value to set for the body property.
     */
    public void setBody(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("body", value);
    }
    /**
     * Sets the clearSecret property value. Remove the signing secret on save
     * @param value Value to set for the clearSecret property.
     */
    public void setClearSecret(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("clearSecret", value);
    }
    /**
     * Sets the headers property value. Up to 5 request headers
     * @param value Value to set for the headers property.
     */
    public void setHeaders(@jakarta.annotation.Nullable final java.util.List<AutomationHttpHeaderInput> value) {
        this.backingStore.set("headers", value);
    }
    /**
     * Sets the id property value. The Step&apos;s id; omitted, the Step is given one. Send the id it was read with so the Step keeps its secrets.
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the name property value. The Step&apos;s name, fixed when it is created: later Steps read the response it kept as`http.&lt;name&gt;` (ADR 0161). A save that renames the Step, or gives it a name another HTTP stepor Wait for event of the Automation holds, in any version, is refused, naming the Step.
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the secret property value. Signing secret, a Standard Webhooks key (base64, optionally prefixed `whsec_`): when set, the request is signed with Standard Webhooks. Omitted or blank, an edited Step keeps the stored secret.
     * @param value Value to set for the secret property.
     */
    public void setSecret(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("secret", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final HttpStepInputType value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the url property value. Hook URL to POST to, trimmed. Omitted or blank, an edited Step keeps the stored URL. Up to 2 KiB, http or https.
     * @param value Value to set for the url property.
     */
    public void setUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("url", value);
    }
}
