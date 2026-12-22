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
 * The desired settings and last confirmed state of a topic.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TopicSubscription implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TopicSubscription} and sets the default values.
     */
    public TopicSubscription() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TopicSubscription}
     */
    @jakarta.annotation.Nonnull
    public static TopicSubscription createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TopicSubscription();
    }
    /**
     * Gets the active property value. The active property
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getActive() {
        return this.backingStore.get("active");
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
     * Gets the canActivate property value. The canActivate property
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCanActivate() {
        return this.backingStore.get("canActivate");
    }
    /**
     * Gets the canRemove property value. The canRemove property
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCanRemove() {
        return this.backingStore.get("canRemove");
    }
    /**
     * Gets the desiredActive property value. The desiredActive property
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getDesiredActive() {
        return this.backingStore.get("desiredActive");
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(11);
        deserializerMap.put("active", (n) -> { this.setActive(n.getBooleanValue()); });
        deserializerMap.put("canActivate", (n) -> { this.setCanActivate(n.getBooleanValue()); });
        deserializerMap.put("canRemove", (n) -> { this.setCanRemove(n.getBooleanValue()); });
        deserializerMap.put("desiredActive", (n) -> { this.setDesiredActive(n.getBooleanValue()); });
        deserializerMap.put("displayName", (n) -> { this.setDisplayName(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("issue", (n) -> { this.setIssue(n.getEnumValue(ConnectionCheckIssue::forValue)); });
        deserializerMap.put("offered", (n) -> { this.setOffered(n.getBooleanValue()); });
        deserializerMap.put("parameters", (n) -> { this.setParameters(n.getObjectValue(ConnectionSettings::createFromDiscriminatorValue)); });
        deserializerMap.put("parametersSchema", (n) -> { this.setParametersSchema(n.getStringValue()); });
        deserializerMap.put("state", (n) -> { this.setState(n.getEnumValue(TopicSubscriptionState::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The id property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the issue property value. What an account check found standing in the account&apos;s way.
     * @return a {@link ConnectionCheckIssue}
     */
    @jakarta.annotation.Nullable
    public ConnectionCheckIssue getIssue() {
        return this.backingStore.get("issue");
    }
    /**
     * Gets the offered property value. False when the service no longer offers the topic: it cannot be changed, only removed here,and the service may keep the registration it made.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getOffered() {
        return this.backingStore.get("offered");
    }
    /**
     * Gets the parameters property value. Write-only account settings. Field names come from the installed Provider manifest.
     * @return a {@link ConnectionSettings}
     */
    @jakarta.annotation.Nullable
    public ConnectionSettings getParameters() {
        return this.backingStore.get("parameters");
    }
    /**
     * Gets the parametersSchema property value. The parametersSchema property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getParametersSchema() {
        return this.backingStore.get("parametersSchema");
    }
    /**
     * Gets the state property value. The state property
     * @return a {@link TopicSubscriptionState}
     */
    @jakarta.annotation.Nullable
    public TopicSubscriptionState getState() {
        return this.backingStore.get("state");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeBooleanValue("active", this.getActive());
        writer.writeBooleanValue("canActivate", this.getCanActivate());
        writer.writeBooleanValue("canRemove", this.getCanRemove());
        writer.writeBooleanValue("desiredActive", this.getDesiredActive());
        writer.writeStringValue("displayName", this.getDisplayName());
        writer.writeStringValue("id", this.getId());
        writer.writeEnumValue("issue", this.getIssue());
        writer.writeBooleanValue("offered", this.getOffered());
        writer.writeObjectValue("parameters", this.getParameters());
        writer.writeStringValue("parametersSchema", this.getParametersSchema());
        writer.writeEnumValue("state", this.getState());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the active property value. The active property
     * @param value Value to set for the active property.
     */
    public void setActive(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("active", value);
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
     * Sets the canActivate property value. The canActivate property
     * @param value Value to set for the canActivate property.
     */
    public void setCanActivate(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("canActivate", value);
    }
    /**
     * Sets the canRemove property value. The canRemove property
     * @param value Value to set for the canRemove property.
     */
    public void setCanRemove(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("canRemove", value);
    }
    /**
     * Sets the desiredActive property value. The desiredActive property
     * @param value Value to set for the desiredActive property.
     */
    public void setDesiredActive(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("desiredActive", value);
    }
    /**
     * Sets the displayName property value. The displayName property
     * @param value Value to set for the displayName property.
     */
    public void setDisplayName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("displayName", value);
    }
    /**
     * Sets the id property value. The id property
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the issue property value. What an account check found standing in the account&apos;s way.
     * @param value Value to set for the issue property.
     */
    public void setIssue(@jakarta.annotation.Nullable final ConnectionCheckIssue value) {
        this.backingStore.set("issue", value);
    }
    /**
     * Sets the offered property value. False when the service no longer offers the topic: it cannot be changed, only removed here,and the service may keep the registration it made.
     * @param value Value to set for the offered property.
     */
    public void setOffered(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("offered", value);
    }
    /**
     * Sets the parameters property value. Write-only account settings. Field names come from the installed Provider manifest.
     * @param value Value to set for the parameters property.
     */
    public void setParameters(@jakarta.annotation.Nullable final ConnectionSettings value) {
        this.backingStore.set("parameters", value);
    }
    /**
     * Sets the parametersSchema property value. The parametersSchema property
     * @param value Value to set for the parametersSchema property.
     */
    public void setParametersSchema(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("parametersSchema", value);
    }
    /**
     * Sets the state property value. The state property
     * @param value Value to set for the state property.
     */
    public void setState(@jakarta.annotation.Nullable final TopicSubscriptionState value) {
        this.backingStore.set("state", value);
    }
}
