<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * The results of the whole Workspace over a period and over the one before it (ADR 0370)
*/
class AnalyticsOverviewResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AnalyticsOverviewResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AnalyticsOverviewResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AnalyticsOverviewResource {
        return new AnalyticsOverviewResource();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the asOf property value. The moment the figures are of. A period that ends today holds a day that is not over.
     * @return DateTime|null
    */
    public function getAsOf(): ?DateTime {
        $val = $this->getBackingStore()->get('asOf');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'asOf'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channels property value. A row for each Channel the Workspace can send on, or sent on in either period
     * @return array<AnalyticsChannel>|null
    */
    public function getChannels(): ?array {
        $val = $this->getBackingStore()->get('channels');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AnalyticsChannel::class);
            /** @var array<AnalyticsChannel>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channels'");
    }

    /**
     * Gets the contacts property value. The Contacts of the Workspace
     * @return AnalyticsContacts|null
    */
    public function getContacts(): ?AnalyticsContacts {
        $val = $this->getBackingStore()->get('contacts');
        if (is_null($val) || $val instanceof AnalyticsContacts) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contacts'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'asOf' => fn(ParseNode $n) => $o->setAsOf($n->getDateTimeValue()),
            'channels' => fn(ParseNode $n) => $o->setChannels($n->getCollectionOfObjectValues([AnalyticsChannel::class, 'createFromDiscriminatorValue'])),
            'contacts' => fn(ParseNode $n) => $o->setContacts($n->getObjectValue([AnalyticsContacts::class, 'createFromDiscriminatorValue'])),
            'period' => fn(ParseNode $n) => $o->setPeriod($n->getObjectValue([AnalyticsDays::class, 'createFromDiscriminatorValue'])),
            'previousPeriod' => fn(ParseNode $n) => $o->setPreviousPeriod($n->getObjectValue([AnalyticsDays::class, 'createFromDiscriminatorValue'])),
            'revenue' => fn(ParseNode $n) => $o->setRevenue($n->getObjectValue([AnalyticsRevenue::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the period property value. The period asked for
     * @return AnalyticsDays|null
    */
    public function getPeriod(): ?AnalyticsDays {
        $val = $this->getBackingStore()->get('period');
        if (is_null($val) || $val instanceof AnalyticsDays) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'period'");
    }

    /**
     * Gets the previousPeriod property value. As many Report days just before it: each `previous`
     * @return AnalyticsDays|null
    */
    public function getPreviousPeriod(): ?AnalyticsDays {
        $val = $this->getBackingStore()->get('previousPeriod');
        if (is_null($val) || $val instanceof AnalyticsDays) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'previousPeriod'");
    }

    /**
     * Gets the revenue property value. Revenue of the whole Workspace
     * @return AnalyticsRevenue|null
    */
    public function getRevenue(): ?AnalyticsRevenue {
        $val = $this->getBackingStore()->get('revenue');
        if (is_null($val) || $val instanceof AnalyticsRevenue) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revenue'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeDateTimeValue('asOf', $this->getAsOf());
        $writer->writeCollectionOfObjectValues('channels', $this->getChannels());
        $writer->writeObjectValue('contacts', $this->getContacts());
        $writer->writeObjectValue('period', $this->getPeriod());
        $writer->writeObjectValue('previousPeriod', $this->getPreviousPeriod());
        $writer->writeObjectValue('revenue', $this->getRevenue());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the asOf property value. The moment the figures are of. A period that ends today holds a day that is not over.
     * @param DateTime|null $value Value to set for the asOf property.
    */
    public function setAsOf(?DateTime $value): void {
        $this->getBackingStore()->set('asOf', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channels property value. A row for each Channel the Workspace can send on, or sent on in either period
     * @param array<AnalyticsChannel>|null $value Value to set for the channels property.
    */
    public function setChannels(?array $value): void {
        $this->getBackingStore()->set('channels', $value);
    }

    /**
     * Sets the contacts property value. The Contacts of the Workspace
     * @param AnalyticsContacts|null $value Value to set for the contacts property.
    */
    public function setContacts(?AnalyticsContacts $value): void {
        $this->getBackingStore()->set('contacts', $value);
    }

    /**
     * Sets the period property value. The period asked for
     * @param AnalyticsDays|null $value Value to set for the period property.
    */
    public function setPeriod(?AnalyticsDays $value): void {
        $this->getBackingStore()->set('period', $value);
    }

    /**
     * Sets the previousPeriod property value. As many Report days just before it: each `previous`
     * @param AnalyticsDays|null $value Value to set for the previousPeriod property.
    */
    public function setPreviousPeriod(?AnalyticsDays $value): void {
        $this->getBackingStore()->set('previousPeriod', $value);
    }

    /**
     * Sets the revenue property value. Revenue of the whole Workspace
     * @param AnalyticsRevenue|null $value Value to set for the revenue property.
    */
    public function setRevenue(?AnalyticsRevenue $value): void {
        $this->getBackingStore()->set('revenue', $value);
    }

}
