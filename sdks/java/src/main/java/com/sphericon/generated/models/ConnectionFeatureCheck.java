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
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConnectionFeatureCheck implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ConnectionFeatureCheck} and sets the default values.
     */
    public ConnectionFeatureCheck() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ConnectionFeatureCheck}
     */
    @jakarta.annotation.Nonnull
    public static ConnectionFeatureCheck createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ConnectionFeatureCheck();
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
     * Gets the availability property value. Whether an account check found the account, a permission or a feature available.
     * @return a {@link ConnectionCheckState}
     */
    @jakarta.annotation.Nullable
    public ConnectionCheckState getAvailability() {
        return this.backingStore.get("availability");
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
     * Gets the capability property value. A capability an installed adapter offers.
     * @return a {@link ProviderCapability}
     */
    @jakarta.annotation.Nullable
    public ProviderCapability getCapability() {
        return this.backingStore.get("capability");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("availability", (n) -> { this.setAvailability(n.getEnumValue(ConnectionCheckState::forValue)); });
        deserializerMap.put("capability", (n) -> { this.setCapability(n.getEnumValue(ProviderCapability::forValue)); });
        deserializerMap.put("hookState", (n) -> { this.setHookState(n.getEnumValue(ConnectionHookState::forValue)); });
        deserializerMap.put("issue", (n) -> { this.setIssue(n.getEnumValue(ConnectionCheckIssue::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the hookState property value. Present for delivery callbacks only.
     * @return a {@link ConnectionHookState}
     */
    @jakarta.annotation.Nullable
    public ConnectionHookState getHookState() {
        return this.backingStore.get("hookState");
    }
    /**
     * Gets the issue property value. Absent when the check found nothing in the feature&apos;s way.
     * @return a {@link ConnectionCheckIssue}
     */
    @jakarta.annotation.Nullable
    public ConnectionCheckIssue getIssue() {
        return this.backingStore.get("issue");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("availability", this.getAvailability());
        writer.writeEnumValue("capability", this.getCapability());
        writer.writeEnumValue("hookState", this.getHookState());
        writer.writeEnumValue("issue", this.getIssue());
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
     * Sets the availability property value. Whether an account check found the account, a permission or a feature available.
     * @param value Value to set for the availability property.
     */
    public void setAvailability(@jakarta.annotation.Nullable final ConnectionCheckState value) {
        this.backingStore.set("availability", value);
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
     * Sets the capability property value. A capability an installed adapter offers.
     * @param value Value to set for the capability property.
     */
    public void setCapability(@jakarta.annotation.Nullable final ProviderCapability value) {
        this.backingStore.set("capability", value);
    }
    /**
     * Sets the hookState property value. Present for delivery callbacks only.
     * @param value Value to set for the hookState property.
     */
    public void setHookState(@jakarta.annotation.Nullable final ConnectionHookState value) {
        this.backingStore.set("hookState", value);
    }
    /**
     * Sets the issue property value. Absent when the check found nothing in the feature&apos;s way.
     * @param value Value to set for the issue property.
     */
    public void setIssue(@jakarta.annotation.Nullable final ConnectionCheckIssue value) {
        this.backingStore.set("issue", value);
    }
}
