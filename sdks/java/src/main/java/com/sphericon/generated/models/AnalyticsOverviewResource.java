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
 * The results of the whole Workspace over a period and over the one before it (ADR 0370)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AnalyticsOverviewResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AnalyticsOverviewResource} and sets the default values.
     */
    public AnalyticsOverviewResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AnalyticsOverviewResource}
     */
    @jakarta.annotation.Nonnull
    public static AnalyticsOverviewResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AnalyticsOverviewResource();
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
     * Gets the asOf property value. The moment the figures are of. A period that ends today holds a day that is not over.
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getAsOf() {
        return this.backingStore.get("asOf");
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
     * Gets the channels property value. A row for each Channel the Workspace can send on, or sent on in either period
     * @return a {@link java.util.List<AnalyticsChannel>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<AnalyticsChannel> getChannels() {
        return this.backingStore.get("channels");
    }
    /**
     * Gets the contacts property value. The Contacts of the Workspace
     * @return a {@link AnalyticsContacts}
     */
    @jakarta.annotation.Nullable
    public AnalyticsContacts getContacts() {
        return this.backingStore.get("contacts");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("asOf", (n) -> { this.setAsOf(n.getOffsetDateTimeValue()); });
        deserializerMap.put("channels", (n) -> { this.setChannels(n.getCollectionOfObjectValues(AnalyticsChannel::createFromDiscriminatorValue)); });
        deserializerMap.put("contacts", (n) -> { this.setContacts(n.getObjectValue(AnalyticsContacts::createFromDiscriminatorValue)); });
        deserializerMap.put("period", (n) -> { this.setPeriod(n.getObjectValue(AnalyticsDays::createFromDiscriminatorValue)); });
        deserializerMap.put("previousPeriod", (n) -> { this.setPreviousPeriod(n.getObjectValue(AnalyticsDays::createFromDiscriminatorValue)); });
        deserializerMap.put("revenue", (n) -> { this.setRevenue(n.getObjectValue(AnalyticsRevenue::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the period property value. The period asked for
     * @return a {@link AnalyticsDays}
     */
    @jakarta.annotation.Nullable
    public AnalyticsDays getPeriod() {
        return this.backingStore.get("period");
    }
    /**
     * Gets the previousPeriod property value. As many Report days just before it: each `previous`
     * @return a {@link AnalyticsDays}
     */
    @jakarta.annotation.Nullable
    public AnalyticsDays getPreviousPeriod() {
        return this.backingStore.get("previousPeriod");
    }
    /**
     * Gets the revenue property value. Revenue of the whole Workspace
     * @return a {@link AnalyticsRevenue}
     */
    @jakarta.annotation.Nullable
    public AnalyticsRevenue getRevenue() {
        return this.backingStore.get("revenue");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeOffsetDateTimeValue("asOf", this.getAsOf());
        writer.writeCollectionOfObjectValues("channels", this.getChannels());
        writer.writeObjectValue("contacts", this.getContacts());
        writer.writeObjectValue("period", this.getPeriod());
        writer.writeObjectValue("previousPeriod", this.getPreviousPeriod());
        writer.writeObjectValue("revenue", this.getRevenue());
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
     * Sets the asOf property value. The moment the figures are of. A period that ends today holds a day that is not over.
     * @param value Value to set for the asOf property.
     */
    public void setAsOf(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("asOf", value);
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
     * Sets the channels property value. A row for each Channel the Workspace can send on, or sent on in either period
     * @param value Value to set for the channels property.
     */
    public void setChannels(@jakarta.annotation.Nullable final java.util.List<AnalyticsChannel> value) {
        this.backingStore.set("channels", value);
    }
    /**
     * Sets the contacts property value. The Contacts of the Workspace
     * @param value Value to set for the contacts property.
     */
    public void setContacts(@jakarta.annotation.Nullable final AnalyticsContacts value) {
        this.backingStore.set("contacts", value);
    }
    /**
     * Sets the period property value. The period asked for
     * @param value Value to set for the period property.
     */
    public void setPeriod(@jakarta.annotation.Nullable final AnalyticsDays value) {
        this.backingStore.set("period", value);
    }
    /**
     * Sets the previousPeriod property value. As many Report days just before it: each `previous`
     * @param value Value to set for the previousPeriod property.
     */
    public void setPreviousPeriod(@jakarta.annotation.Nullable final AnalyticsDays value) {
        this.backingStore.set("previousPeriod", value);
    }
    /**
     * Sets the revenue property value. Revenue of the whole Workspace
     * @param value Value to set for the revenue property.
     */
    public void setRevenue(@jakarta.annotation.Nullable final AnalyticsRevenue value) {
        this.backingStore.set("revenue", value);
    }
}
