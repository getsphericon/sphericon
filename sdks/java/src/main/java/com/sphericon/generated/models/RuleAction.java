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
 * One Action of a Rule, run in order when the Rule fires. A flat shape: tag actions carry the tag name, http actions the call.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RuleAction implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link RuleAction} and sets the default values.
     */
    public RuleAction() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link RuleAction}
     */
    @jakarta.annotation.Nonnull
    public static RuleAction createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new RuleAction();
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
     * Gets the automationId property value. Automation to enroll the Contact in, once ever (enroll_automation)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAutomationId() {
        return this.backingStore.get("automationId");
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
     * Gets the body property value. Liquid JSON request body (http actions): Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped, up to 64 KiB, must render to valid JSON
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getBody() {
        return this.backingStore.get("body");
    }
    /**
     * Gets the clearSecret property value. Remove the signing secret on save (http actions)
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(10);
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getStringValue()); });
        deserializerMap.put("body", (n) -> { this.setBody(n.getStringValue()); });
        deserializerMap.put("clearSecret", (n) -> { this.setClearSecret(n.getBooleanValue()); });
        deserializerMap.put("hasSecret", (n) -> { this.setHasSecret(n.getBooleanValue()); });
        deserializerMap.put("headers", (n) -> { this.setHeaders(n.getCollectionOfObjectValues(AutomationHttpHeader::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("secret", (n) -> { this.setSecret(n.getStringValue()); });
        deserializerMap.put("tag", (n) -> { this.setTag(n.getStringValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(RuleActionType::forValue)); });
        deserializerMap.put("url", (n) -> { this.setUrl(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the hasSecret property value. Whether a signing secret is stored (http actions, read only)
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getHasSecret() {
        return this.backingStore.get("hasSecret");
    }
    /**
     * Gets the headers property value. Up to 5 request headers (http actions). On read, only the names are returned.
     * @return a {@link java.util.List<AutomationHttpHeader>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AutomationHttpHeader> getHeaders() {
        return this.backingStore.get("headers");
    }
    /**
     * Gets the id property value. Action id (http actions). Assigned on save; send it back on edit so the action keeps its secrets.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the secret property value. Signing secret (http actions): when set, the request is signed with Standard Webhooks. Never returned. Omit it when editing to keep the stored secret.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSecret() {
        return this.backingStore.get("secret");
    }
    /**
     * Gets the tag property value. Tag name to apply to or remove from the Contact (apply_tag and remove_tag)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTag() {
        return this.backingStore.get("tag");
    }
    /**
     * Gets the type property value. Action kind
     * @return a {@link RuleActionType}
     */
    @jakarta.annotation.Nullable
    public RuleActionType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the url property value. URL to POST to (http actions). A secret: never returned. Omit it when editing to keep the stored URL. Up to 2 KiB, http or https.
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
        writer.writeStringValue("automationId", this.getAutomationId());
        writer.writeStringValue("body", this.getBody());
        writer.writeBooleanValue("clearSecret", this.getClearSecret());
        writer.writeBooleanValue("hasSecret", this.getHasSecret());
        writer.writeCollectionOfObjectValues("headers", this.getHeaders());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("secret", this.getSecret());
        writer.writeStringValue("tag", this.getTag());
        writer.writeEnumValue("type", this.getType());
        writer.writeStringValue("url", this.getUrl());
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
     * Sets the automationId property value. Automation to enroll the Contact in, once ever (enroll_automation)
     * @param value Value to set for the automationId property.
     */
    public void setAutomationId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("automationId", value);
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
     * Sets the body property value. Liquid JSON request body (http actions): Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped, up to 64 KiB, must render to valid JSON
     * @param value Value to set for the body property.
     */
    public void setBody(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("body", value);
    }
    /**
     * Sets the clearSecret property value. Remove the signing secret on save (http actions)
     * @param value Value to set for the clearSecret property.
     */
    public void setClearSecret(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("clearSecret", value);
    }
    /**
     * Sets the hasSecret property value. Whether a signing secret is stored (http actions, read only)
     * @param value Value to set for the hasSecret property.
     */
    public void setHasSecret(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("hasSecret", value);
    }
    /**
     * Sets the headers property value. Up to 5 request headers (http actions). On read, only the names are returned.
     * @param value Value to set for the headers property.
     */
    public void setHeaders(@jakarta.annotation.Nullable final java.util.List<AutomationHttpHeader> value) {
        this.backingStore.set("headers", value);
    }
    /**
     * Sets the id property value. Action id (http actions). Assigned on save; send it back on edit so the action keeps its secrets.
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the secret property value. Signing secret (http actions): when set, the request is signed with Standard Webhooks. Never returned. Omit it when editing to keep the stored secret.
     * @param value Value to set for the secret property.
     */
    public void setSecret(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("secret", value);
    }
    /**
     * Sets the tag property value. Tag name to apply to or remove from the Contact (apply_tag and remove_tag)
     * @param value Value to set for the tag property.
     */
    public void setTag(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("tag", value);
    }
    /**
     * Sets the type property value. Action kind
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final RuleActionType value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the url property value. URL to POST to (http actions). A secret: never returned. Omit it when editing to keep the stored URL. Up to 2 KiB, http or https.
     * @param value Value to set for the url property.
     */
    public void setUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("url", value);
    }
}
