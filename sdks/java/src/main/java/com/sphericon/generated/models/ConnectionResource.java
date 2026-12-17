package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * A named authorization to use a Provider account in this Workspace.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConnectionResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ConnectionResource} and sets the default values.
     */
    public ConnectionResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ConnectionResource}
     */
    @jakarta.annotation.Nonnull
    public static ConnectionResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ConnectionResource();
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
     * Gets the canChangeAuthorization property value. Whether Workspace managers may replace its credentials.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCanChangeAuthorization() {
        return this.backingStore.get("canChangeAuthorization");
    }
    /**
     * Gets the canDelete property value. Whether Workspace managers may remove it when it has no uses.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCanDelete() {
        return this.backingStore.get("canDelete");
    }
    /**
     * Gets the canSetPause property value. Whether Workspace managers may pause or resume it.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCanSetPause() {
        return this.backingStore.get("canSetPause");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(11);
        deserializerMap.put("canChangeAuthorization", (n) -> { this.setCanChangeAuthorization(n.getBooleanValue()); });
        deserializerMap.put("canDelete", (n) -> { this.setCanDelete(n.getBooleanValue()); });
        deserializerMap.put("canSetPause", (n) -> { this.setCanSetPause(n.getBooleanValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("lastOrderConflictAt", (n) -> { this.setLastOrderConflictAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("managed", (n) -> { this.setManaged(n.getBooleanValue()); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("orderSubscriptionState", (n) -> { this.setOrderSubscriptionState(n.getEnumValue(OrderSubscriptionState::forValue)); });
        deserializerMap.put("paused", (n) -> { this.setPaused(n.getBooleanValue()); });
        deserializerMap.put("providerId", (n) -> { this.setProviderId(n.getStringValue()); });
        deserializerMap.put("settingsVersion", (n) -> { this.setSettingsVersion(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the lastOrderConflictAt property value. When a verified order most recently conflicted with an accepted financial fact.
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getLastOrderConflictAt() {
        return this.backingStore.get("lastOrderConflictAt");
    }
    /**
     * Gets the managed property value. Whether the Instance operator provisioned this Connection.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getManaged() {
        return this.backingStore.get("managed");
    }
    /**
     * Gets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the orderSubscriptionState property value. Registration or release may require a retry if the provider call was interrupted.
     * @return a {@link OrderSubscriptionState}
     */
    @jakarta.annotation.Nullable
    public OrderSubscriptionState getOrderSubscriptionState() {
        return this.backingStore.get("orderSubscriptionState");
    }
    /**
     * Gets the paused property value. Whether this Connection suspends every attached use.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getPaused() {
        return this.backingStore.get("paused");
    }
    /**
     * Gets the providerId property value. The stable Provider identifier.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getProviderId() {
        return this.backingStore.get("providerId");
    }
    /**
     * Gets the settingsVersion property value. The version of the stored account settings.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSettingsVersion() {
        return this.backingStore.get("settingsVersion");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeBooleanValue("canChangeAuthorization", this.getCanChangeAuthorization());
        writer.writeBooleanValue("canDelete", this.getCanDelete());
        writer.writeBooleanValue("canSetPause", this.getCanSetPause());
        writer.writeStringValue("id", this.getId());
        writer.writeOffsetDateTimeValue("lastOrderConflictAt", this.getLastOrderConflictAt());
        writer.writeBooleanValue("managed", this.getManaged());
        writer.writeStringValue("name", this.getName());
        writer.writeEnumValue("orderSubscriptionState", this.getOrderSubscriptionState());
        writer.writeBooleanValue("paused", this.getPaused());
        writer.writeStringValue("providerId", this.getProviderId());
        writer.writeIntegerValue("settingsVersion", this.getSettingsVersion());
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
     * Sets the canChangeAuthorization property value. Whether Workspace managers may replace its credentials.
     * @param value Value to set for the canChangeAuthorization property.
     */
    public void setCanChangeAuthorization(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("canChangeAuthorization", value);
    }
    /**
     * Sets the canDelete property value. Whether Workspace managers may remove it when it has no uses.
     * @param value Value to set for the canDelete property.
     */
    public void setCanDelete(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("canDelete", value);
    }
    /**
     * Sets the canSetPause property value. Whether Workspace managers may pause or resume it.
     * @param value Value to set for the canSetPause property.
     */
    public void setCanSetPause(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("canSetPause", value);
    }
    /**
     * Sets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the lastOrderConflictAt property value. When a verified order most recently conflicted with an accepted financial fact.
     * @param value Value to set for the lastOrderConflictAt property.
     */
    public void setLastOrderConflictAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("lastOrderConflictAt", value);
    }
    /**
     * Sets the managed property value. Whether the Instance operator provisioned this Connection.
     * @param value Value to set for the managed property.
     */
    public void setManaged(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("managed", value);
    }
    /**
     * Sets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the orderSubscriptionState property value. Registration or release may require a retry if the provider call was interrupted.
     * @param value Value to set for the orderSubscriptionState property.
     */
    public void setOrderSubscriptionState(@jakarta.annotation.Nullable final OrderSubscriptionState value) {
        this.backingStore.set("orderSubscriptionState", value);
    }
    /**
     * Sets the paused property value. Whether this Connection suspends every attached use.
     * @param value Value to set for the paused property.
     */
    public void setPaused(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("paused", value);
    }
    /**
     * Sets the providerId property value. The stable Provider identifier.
     * @param value Value to set for the providerId property.
     */
    public void setProviderId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("providerId", value);
    }
    /**
     * Sets the settingsVersion property value. The version of the stored account settings.
     * @param value Value to set for the settingsVersion property.
     */
    public void setSettingsVersion(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("settingsVersion", value);
    }
}
