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
 * Account checks are independent of stored activation state.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConnectionCheck implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ConnectionCheck} and sets the default values.
     */
    public ConnectionCheck() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ConnectionCheck}
     */
    @jakarta.annotation.Nonnull
    public static ConnectionCheck createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ConnectionCheck();
    }
    /**
     * Gets the access property value. Whether an account check found the account, a permission or a feature available.
     * @return a {@link ConnectionCheckState}
     */
    @jakarta.annotation.Nullable
    public ConnectionCheckState getAccess() {
        return this.backingStore.get("access");
    }
    /**
     * Gets the accountBalance property value. The accountBalance property
     * @return a {@link ConnectionAccountBalance}
     */
    @jakarta.annotation.Nullable
    public ConnectionAccountBalance getAccountBalance() {
        return this.backingStore.get("accountBalance");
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
     * Gets the features property value. The features property
     * @return a {@link java.util.List<ConnectionFeatureCheck>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ConnectionFeatureCheck> getFeatures() {
        return this.backingStore.get("features");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("access", (n) -> { this.setAccess(n.getEnumValue(ConnectionCheckState::forValue)); });
        deserializerMap.put("accountBalance", (n) -> { this.setAccountBalance(n.getObjectValue(ConnectionAccountBalance::createFromDiscriminatorValue)); });
        deserializerMap.put("features", (n) -> { this.setFeatures(n.getCollectionOfObjectValues(ConnectionFeatureCheck::createFromDiscriminatorValue)); });
        deserializerMap.put("issue", (n) -> { this.setIssue(n.getEnumValue(ConnectionCheckIssue::forValue)); });
        deserializerMap.put("permissions", (n) -> { this.setPermissions(n.getCollectionOfObjectValues(ConnectionPermissionCheck::createFromDiscriminatorValue)); });
        deserializerMap.put("warnings", (n) -> { this.setWarnings(n.getCollectionOfObjectValues(SenderWarning::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the issue property value. Absent when the check found nothing in the account&apos;s way.
     * @return a {@link ConnectionCheckIssue}
     */
    @jakarta.annotation.Nullable
    public ConnectionCheckIssue getIssue() {
        return this.backingStore.get("issue");
    }
    /**
     * Gets the permissions property value. The permissions property
     * @return a {@link java.util.List<ConnectionPermissionCheck>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ConnectionPermissionCheck> getPermissions() {
        return this.backingStore.get("permissions");
    }
    /**
     * Gets the warnings property value. What the check found wrong with a setting, by code and property.
     * @return a {@link java.util.List<SenderWarning>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<SenderWarning> getWarnings() {
        return this.backingStore.get("warnings");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("access", this.getAccess());
        writer.writeObjectValue("accountBalance", this.getAccountBalance());
        writer.writeCollectionOfObjectValues("features", this.getFeatures());
        writer.writeEnumValue("issue", this.getIssue());
        writer.writeCollectionOfObjectValues("permissions", this.getPermissions());
        writer.writeCollectionOfObjectValues("warnings", this.getWarnings());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the access property value. Whether an account check found the account, a permission or a feature available.
     * @param value Value to set for the access property.
     */
    public void setAccess(@jakarta.annotation.Nullable final ConnectionCheckState value) {
        this.backingStore.set("access", value);
    }
    /**
     * Sets the accountBalance property value. The accountBalance property
     * @param value Value to set for the accountBalance property.
     */
    public void setAccountBalance(@jakarta.annotation.Nullable final ConnectionAccountBalance value) {
        this.backingStore.set("accountBalance", value);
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
     * Sets the features property value. The features property
     * @param value Value to set for the features property.
     */
    public void setFeatures(@jakarta.annotation.Nullable final java.util.List<ConnectionFeatureCheck> value) {
        this.backingStore.set("features", value);
    }
    /**
     * Sets the issue property value. Absent when the check found nothing in the account&apos;s way.
     * @param value Value to set for the issue property.
     */
    public void setIssue(@jakarta.annotation.Nullable final ConnectionCheckIssue value) {
        this.backingStore.set("issue", value);
    }
    /**
     * Sets the permissions property value. The permissions property
     * @param value Value to set for the permissions property.
     */
    public void setPermissions(@jakarta.annotation.Nullable final java.util.List<ConnectionPermissionCheck> value) {
        this.backingStore.set("permissions", value);
    }
    /**
     * Sets the warnings property value. What the check found wrong with a setting, by code and property.
     * @param value Value to set for the warnings property.
     */
    public void setWarnings(@jakarta.annotation.Nullable final java.util.List<SenderWarning> value) {
        this.backingStore.set("warnings", value);
    }
}
