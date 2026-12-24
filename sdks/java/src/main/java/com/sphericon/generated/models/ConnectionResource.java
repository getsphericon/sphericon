package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.ParseNodeHelper;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(15);
        deserializerMap.put("canChangeAuthorization", (n) -> { this.setCanChangeAuthorization(n.getBooleanValue()); });
        deserializerMap.put("canDelete", (n) -> { this.setCanDelete(n.getBooleanValue()); });
        deserializerMap.put("canSetPause", (n) -> { this.setCanSetPause(n.getBooleanValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("managed", (n) -> { this.setManaged(n.getBooleanValue()); });
        deserializerMap.put("maxPerDay", (n) -> { this.setMaxPerDay(n.getObjectValue(ConnectionResourceMaxPerDay::createFromDiscriminatorValue)); });
        deserializerMap.put("maxPerSecond", (n) -> { this.setMaxPerSecond(n.getObjectValue(ConnectionResourceMaxPerSecond::createFromDiscriminatorValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("needsAttention", (n) -> { this.setNeedsAttention(n.getBooleanValue()); });
        deserializerMap.put("paused", (n) -> { this.setPaused(n.getBooleanValue()); });
        deserializerMap.put("providerId", (n) -> { this.setProviderId(n.getStringValue()); });
        deserializerMap.put("providerLimit", (n) -> { this.setProviderLimit(n.getObjectValue(ProviderLimitStatus::createFromDiscriminatorValue)); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("settingsVersion", (n) -> { this.setSettingsVersion(n.getIntegerValue()); });
        deserializerMap.put("standing", (n) -> { this.setStanding(n.getObjectValue(ConnectionStanding::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The Connection ID.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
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
     * Gets the maxPerDay property value. Provider limit set on the Connection: most messages per rolling 24 hours, shared by every Integration through it; null means none set
     * @return a {@link ConnectionResourceMaxPerDay}
     */
    @jakarta.annotation.Nullable
    public ConnectionResourceMaxPerDay getMaxPerDay() {
        return this.backingStore.get("maxPerDay");
    }
    /**
     * Gets the maxPerSecond property value. Provider limit set on the Connection: most messages per second, shared by every Integration through it (ADR 0327); null means none set
     * @return a {@link ConnectionResourceMaxPerSecond}
     */
    @jakarta.annotation.Nullable
    public ConnectionResourceMaxPerSecond getMaxPerSecond() {
        return this.backingStore.get("maxPerSecond");
    }
    /**
     * Gets the name property value. At most 100 characters; surrounding spaces are trimmed, and a name empty then is refused (400)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the needsAttention property value. Whether this account needs a look (ADR 0305), as the server decides it from `standing`: it holds its Integrations, or its provider has put it on probation or in its sandbox. What one Integration through it needs is not counted, nor is a quota that could not be read.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getNeedsAttention() {
        return this.backingStore.get("needsAttention");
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
     * Gets the providerLimit property value. The Provider limit as enforced: the lower of the one set and the quota the provider reports, the one set on a tie
     * @return a {@link ProviderLimitStatus}
     */
    @jakarta.annotation.Nullable
    public ProviderLimitStatus getProviderLimit() {
        return this.backingStore.get("providerLimit");
    }
    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer&apos;s `ETag`: an update names it in `If-Match`. What the provider says of the account does not move it, nor does a token refresh or a store synchronization
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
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
     * Gets the standing property value. What the provider says about this Connection&apos;s account (ADR 0327): read once for every Integration through it, never per Integration.
     * @return a {@link ConnectionStanding}
     */
    @jakarta.annotation.Nullable
    public ConnectionStanding getStanding() {
        return this.backingStore.get("standing");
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
        writer.writeBooleanValue("managed", this.getManaged());
        writer.writeObjectValue("maxPerDay", this.getMaxPerDay());
        writer.writeObjectValue("maxPerSecond", this.getMaxPerSecond());
        writer.writeStringValue("name", this.getName());
        writer.writeBooleanValue("needsAttention", this.getNeedsAttention());
        writer.writeBooleanValue("paused", this.getPaused());
        writer.writeStringValue("providerId", this.getProviderId());
        writer.writeObjectValue("providerLimit", this.getProviderLimit());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeIntegerValue("settingsVersion", this.getSettingsVersion());
        writer.writeObjectValue("standing", this.getStanding());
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
     * Sets the id property value. The Connection ID.
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the managed property value. Whether the Instance operator provisioned this Connection.
     * @param value Value to set for the managed property.
     */
    public void setManaged(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("managed", value);
    }
    /**
     * Sets the maxPerDay property value. Provider limit set on the Connection: most messages per rolling 24 hours, shared by every Integration through it; null means none set
     * @param value Value to set for the maxPerDay property.
     */
    public void setMaxPerDay(@jakarta.annotation.Nullable final ConnectionResourceMaxPerDay value) {
        this.backingStore.set("maxPerDay", value);
    }
    /**
     * Sets the maxPerSecond property value. Provider limit set on the Connection: most messages per second, shared by every Integration through it (ADR 0327); null means none set
     * @param value Value to set for the maxPerSecond property.
     */
    public void setMaxPerSecond(@jakarta.annotation.Nullable final ConnectionResourceMaxPerSecond value) {
        this.backingStore.set("maxPerSecond", value);
    }
    /**
     * Sets the name property value. At most 100 characters; surrounding spaces are trimmed, and a name empty then is refused (400)
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the needsAttention property value. Whether this account needs a look (ADR 0305), as the server decides it from `standing`: it holds its Integrations, or its provider has put it on probation or in its sandbox. What one Integration through it needs is not counted, nor is a quota that could not be read.
     * @param value Value to set for the needsAttention property.
     */
    public void setNeedsAttention(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("needsAttention", value);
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
     * Sets the providerLimit property value. The Provider limit as enforced: the lower of the one set and the quota the provider reports, the one set on a tie
     * @param value Value to set for the providerLimit property.
     */
    public void setProviderLimit(@jakarta.annotation.Nullable final ProviderLimitStatus value) {
        this.backingStore.set("providerLimit", value);
    }
    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer&apos;s `ETag`: an update names it in `If-Match`. What the provider says of the account does not move it, nor does a token refresh or a store synchronization
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the settingsVersion property value. The version of the stored account settings.
     * @param value Value to set for the settingsVersion property.
     */
    public void setSettingsVersion(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("settingsVersion", value);
    }
    /**
     * Sets the standing property value. What the provider says about this Connection&apos;s account (ADR 0327): read once for every Integration through it, never per Integration.
     * @param value Value to set for the standing property.
     */
    public void setStanding(@jakarta.annotation.Nullable final ConnectionStanding value) {
        this.backingStore.set("standing", value);
    }
    /**
     * Composed type wrapper for classes {@link ConnectionResourceMaxPerDayMember1}, {@link Integer}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ConnectionResourceMaxPerDay implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ConnectionResourceMaxPerDay} and sets the default values.
         */
        public ConnectionResourceMaxPerDay() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ConnectionResourceMaxPerDay}
         */
        @jakarta.annotation.Nonnull
        public static ConnectionResourceMaxPerDay createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ConnectionResourceMaxPerDay result = new ConnectionResourceMaxPerDay();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setConnectionResourceMaxPerDayMember1(new ConnectionResourceMaxPerDayMember1());
            }
            return result;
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
         * Gets the ConnectionResource_maxPerDayMember1 property value. Composed type representation for type {@link ConnectionResourceMaxPerDayMember1}
         * @return a {@link ConnectionResourceMaxPerDayMember1}
         */
        @jakarta.annotation.Nullable
        public ConnectionResourceMaxPerDayMember1 getConnectionResourceMaxPerDayMember1() {
            return this.backingStore.get("connectionResourceMaxPerDayMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getConnectionResourceMaxPerDayMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getConnectionResourceMaxPerDayMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getConnectionResourceMaxPerDayMember1());
            }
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
         * Sets the ConnectionResource_maxPerDayMember1 property value. Composed type representation for type {@link ConnectionResourceMaxPerDayMember1}
         * @param value Value to set for the ConnectionResource_maxPerDayMember1 property.
         */
        public void setConnectionResourceMaxPerDayMember1(@jakarta.annotation.Nullable final ConnectionResourceMaxPerDayMember1 value) {
            this.backingStore.set("connectionResourceMaxPerDayMember1", value);
        }
        /**
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link ConnectionResourceMaxPerSecondMember1}, {@link Integer}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ConnectionResourceMaxPerSecond implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ConnectionResourceMaxPerSecond} and sets the default values.
         */
        public ConnectionResourceMaxPerSecond() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ConnectionResourceMaxPerSecond}
         */
        @jakarta.annotation.Nonnull
        public static ConnectionResourceMaxPerSecond createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ConnectionResourceMaxPerSecond result = new ConnectionResourceMaxPerSecond();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setConnectionResourceMaxPerSecondMember1(new ConnectionResourceMaxPerSecondMember1());
            }
            return result;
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
         * Gets the ConnectionResource_maxPerSecondMember1 property value. Composed type representation for type {@link ConnectionResourceMaxPerSecondMember1}
         * @return a {@link ConnectionResourceMaxPerSecondMember1}
         */
        @jakarta.annotation.Nullable
        public ConnectionResourceMaxPerSecondMember1 getConnectionResourceMaxPerSecondMember1() {
            return this.backingStore.get("connectionResourceMaxPerSecondMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getConnectionResourceMaxPerSecondMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getConnectionResourceMaxPerSecondMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getConnectionResourceMaxPerSecondMember1());
            }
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
         * Sets the ConnectionResource_maxPerSecondMember1 property value. Composed type representation for type {@link ConnectionResourceMaxPerSecondMember1}
         * @param value Value to set for the ConnectionResource_maxPerSecondMember1 property.
         */
        public void setConnectionResourceMaxPerSecondMember1(@jakarta.annotation.Nullable final ConnectionResourceMaxPerSecondMember1 value) {
            this.backingStore.set("connectionResourceMaxPerSecondMember1", value);
        }
        /**
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
    }
}
