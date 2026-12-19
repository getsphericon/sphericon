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
 * Installed Provider metadata independent of any connected account.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ProviderCatalogEntry implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ProviderCatalogEntry} and sets the default values.
     */
    public ProviderCatalogEntry() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ProviderCatalogEntry}
     */
    @jakarta.annotation.Nonnull
    public static ProviderCatalogEntry createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ProviderCatalogEntry();
    }
    /**
     * Gets the accountSchema property value. The accountSchema property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAccountSchema() {
        return this.backingStore.get("accountSchema");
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
     * Gets the capabilities property value. The capabilities property
     * @return a {@link java.util.List<ProviderCapability>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ProviderCapability> getCapabilities() {
        return this.backingStore.get("capabilities");
    }
    /**
     * Gets the categories property value. The categories property
     * @return a {@link java.util.List<ProviderCategory>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ProviderCategory> getCategories() {
        return this.backingStore.get("categories");
    }
    /**
     * Gets the description property value. The description property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDescription() {
        return this.backingStore.get("description");
    }
    /**
     * Gets the displayName property value. The displayName property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDisplayName() {
        return this.backingStore.get("displayName");
    }
    /**
     * Gets the documentationUrl property value. The documentationUrl property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDocumentationUrl() {
        return this.backingStore.get("documentationUrl");
    }
    /**
     * Gets the eventSourceAvailable property value. The selected adapter is available and supports Event source intake.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getEventSourceAvailable() {
        return this.backingStore.get("eventSourceAvailable");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(14);
        deserializerMap.put("accountSchema", (n) -> { this.setAccountSchema(n.getStringValue()); });
        deserializerMap.put("capabilities", (n) -> { this.setCapabilities(n.getCollectionOfEnumValues(ProviderCapability::forValue)); });
        deserializerMap.put("categories", (n) -> { this.setCategories(n.getCollectionOfEnumValues(ProviderCategory::forValue)); });
        deserializerMap.put("description", (n) -> { this.setDescription(n.getStringValue()); });
        deserializerMap.put("displayName", (n) -> { this.setDisplayName(n.getStringValue()); });
        deserializerMap.put("documentationUrl", (n) -> { this.setDocumentationUrl(n.getStringValue()); });
        deserializerMap.put("eventSourceAvailable", (n) -> { this.setEventSourceAvailable(n.getBooleanValue()); });
        deserializerMap.put("iconUrl", (n) -> { this.setIconUrl(n.getStringValue()); });
        deserializerMap.put("maturity", (n) -> { this.setMaturity(n.getEnumValue(ProviderMaturity::forValue)); });
        deserializerMap.put("providerId", (n) -> { this.setProviderId(n.getStringValue()); });
        deserializerMap.put("setup", (n) -> { this.setSetup(n.getEnumValue(ProviderSetup::forValue)); });
        deserializerMap.put("setupInstructions", (n) -> { this.setSetupInstructions(n.getStringValue()); });
        deserializerMap.put("smsSendSchema", (n) -> { this.setSmsSendSchema(n.getStringValue()); });
        deserializerMap.put("unsupported", (n) -> { this.setUnsupported(n.getObjectValue(ProviderUnsupported::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the iconUrl property value. The iconUrl property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getIconUrl() {
        return this.backingStore.get("iconUrl");
    }
    /**
     * Gets the maturity property value. How far the adapter is along; absent when its manifest names none.
     * @return a {@link ProviderMaturity}
     */
    @jakarta.annotation.Nullable
    public ProviderMaturity getMaturity() {
        return this.backingStore.get("maturity");
    }
    /**
     * Gets the providerId property value. The providerId property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getProviderId() {
        return this.backingStore.get("providerId");
    }
    /**
     * Gets the setup property value. How a Workspace sets the Provider up from the catalog, or why it cannot: a setup flow the app understands, or the reason the adapter&apos;s manifest or its executor holds it back.
     * @return a {@link ProviderSetup}
     */
    @jakarta.annotation.Nullable
    public ProviderSetup getSetup() {
        return this.backingStore.get("setup");
    }
    /**
     * Gets the setupInstructions property value. The setupInstructions property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSetupInstructions() {
        return this.backingStore.get("setupInstructions");
    }
    /**
     * Gets the smsSendSchema property value. The smsSendSchema property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSmsSendSchema() {
        return this.backingStore.get("smsSendSchema");
    }
    /**
     * Gets the unsupported property value. Present when `setup` is `unsupportedProvider` because of a setup schema.
     * @return a {@link ProviderUnsupported}
     */
    @jakarta.annotation.Nullable
    public ProviderUnsupported getUnsupported() {
        return this.backingStore.get("unsupported");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("accountSchema", this.getAccountSchema());
        writer.writeCollectionOfEnumValues("capabilities", this.getCapabilities());
        writer.writeCollectionOfEnumValues("categories", this.getCategories());
        writer.writeStringValue("description", this.getDescription());
        writer.writeStringValue("displayName", this.getDisplayName());
        writer.writeStringValue("documentationUrl", this.getDocumentationUrl());
        writer.writeBooleanValue("eventSourceAvailable", this.getEventSourceAvailable());
        writer.writeStringValue("iconUrl", this.getIconUrl());
        writer.writeEnumValue("maturity", this.getMaturity());
        writer.writeStringValue("providerId", this.getProviderId());
        writer.writeEnumValue("setup", this.getSetup());
        writer.writeStringValue("setupInstructions", this.getSetupInstructions());
        writer.writeStringValue("smsSendSchema", this.getSmsSendSchema());
        writer.writeObjectValue("unsupported", this.getUnsupported());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the accountSchema property value. The accountSchema property
     * @param value Value to set for the accountSchema property.
     */
    public void setAccountSchema(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("accountSchema", value);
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
     * Sets the capabilities property value. The capabilities property
     * @param value Value to set for the capabilities property.
     */
    public void setCapabilities(@jakarta.annotation.Nullable final java.util.List<ProviderCapability> value) {
        this.backingStore.set("capabilities", value);
    }
    /**
     * Sets the categories property value. The categories property
     * @param value Value to set for the categories property.
     */
    public void setCategories(@jakarta.annotation.Nullable final java.util.List<ProviderCategory> value) {
        this.backingStore.set("categories", value);
    }
    /**
     * Sets the description property value. The description property
     * @param value Value to set for the description property.
     */
    public void setDescription(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("description", value);
    }
    /**
     * Sets the displayName property value. The displayName property
     * @param value Value to set for the displayName property.
     */
    public void setDisplayName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("displayName", value);
    }
    /**
     * Sets the documentationUrl property value. The documentationUrl property
     * @param value Value to set for the documentationUrl property.
     */
    public void setDocumentationUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("documentationUrl", value);
    }
    /**
     * Sets the eventSourceAvailable property value. The selected adapter is available and supports Event source intake.
     * @param value Value to set for the eventSourceAvailable property.
     */
    public void setEventSourceAvailable(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("eventSourceAvailable", value);
    }
    /**
     * Sets the iconUrl property value. The iconUrl property
     * @param value Value to set for the iconUrl property.
     */
    public void setIconUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("iconUrl", value);
    }
    /**
     * Sets the maturity property value. How far the adapter is along; absent when its manifest names none.
     * @param value Value to set for the maturity property.
     */
    public void setMaturity(@jakarta.annotation.Nullable final ProviderMaturity value) {
        this.backingStore.set("maturity", value);
    }
    /**
     * Sets the providerId property value. The providerId property
     * @param value Value to set for the providerId property.
     */
    public void setProviderId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("providerId", value);
    }
    /**
     * Sets the setup property value. How a Workspace sets the Provider up from the catalog, or why it cannot: a setup flow the app understands, or the reason the adapter&apos;s manifest or its executor holds it back.
     * @param value Value to set for the setup property.
     */
    public void setSetup(@jakarta.annotation.Nullable final ProviderSetup value) {
        this.backingStore.set("setup", value);
    }
    /**
     * Sets the setupInstructions property value. The setupInstructions property
     * @param value Value to set for the setupInstructions property.
     */
    public void setSetupInstructions(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("setupInstructions", value);
    }
    /**
     * Sets the smsSendSchema property value. The smsSendSchema property
     * @param value Value to set for the smsSendSchema property.
     */
    public void setSmsSendSchema(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("smsSendSchema", value);
    }
    /**
     * Sets the unsupported property value. Present when `setup` is `unsupportedProvider` because of a setup schema.
     * @param value Value to set for the unsupported property.
     */
    public void setUnsupported(@jakarta.annotation.Nullable final ProviderUnsupported value) {
        this.backingStore.set("unsupported", value);
    }
}
