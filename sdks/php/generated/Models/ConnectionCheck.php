<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * Account checks are independent of stored activation state.
*/
class ConnectionCheck implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConnectionCheck and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConnectionCheck
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConnectionCheck {
        return new ConnectionCheck();
    }

    /**
     * Gets the access property value. Whether an account check found the account, a permission or a feature available.
     * @return ConnectionCheckState|null
    */
    public function getAccess(): ?ConnectionCheckState {
        $val = $this->getBackingStore()->get('access');
        if (is_null($val) || $val instanceof ConnectionCheckState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'access'");
    }

    /**
     * Gets the accountBalance property value. The accountBalance property
     * @return ConnectionAccountBalance|null
    */
    public function getAccountBalance(): ?ConnectionAccountBalance {
        $val = $this->getBackingStore()->get('accountBalance');
        if (is_null($val) || $val instanceof ConnectionAccountBalance) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'accountBalance'");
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
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the features property value. The features property
     * @return array<ConnectionFeatureCheck>|null
    */
    public function getFeatures(): ?array {
        $val = $this->getBackingStore()->get('features');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ConnectionFeatureCheck::class);
            /** @var array<ConnectionFeatureCheck>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'features'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'access' => fn(ParseNode $n) => $o->setAccess($n->getEnumValue(ConnectionCheckState::class)),
            'accountBalance' => fn(ParseNode $n) => $o->setAccountBalance($n->getObjectValue([ConnectionAccountBalance::class, 'createFromDiscriminatorValue'])),
            'features' => fn(ParseNode $n) => $o->setFeatures($n->getCollectionOfObjectValues([ConnectionFeatureCheck::class, 'createFromDiscriminatorValue'])),
            'issue' => fn(ParseNode $n) => $o->setIssue($n->getEnumValue(ConnectionCheckIssue::class)),
            'permissions' => fn(ParseNode $n) => $o->setPermissions($n->getCollectionOfObjectValues([ConnectionPermissionCheck::class, 'createFromDiscriminatorValue'])),
            'warnings' => fn(ParseNode $n) => $o->setWarnings($n->getCollectionOfObjectValues([SenderWarning::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the issue property value. Absent when the check found nothing in the account's way.
     * @return ConnectionCheckIssue|null
    */
    public function getIssue(): ?ConnectionCheckIssue {
        $val = $this->getBackingStore()->get('issue');
        if (is_null($val) || $val instanceof ConnectionCheckIssue) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'issue'");
    }

    /**
     * Gets the permissions property value. The permissions property
     * @return array<ConnectionPermissionCheck>|null
    */
    public function getPermissions(): ?array {
        $val = $this->getBackingStore()->get('permissions');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ConnectionPermissionCheck::class);
            /** @var array<ConnectionPermissionCheck>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'permissions'");
    }

    /**
     * Gets the warnings property value. What the check found wrong with a setting, by code and property.
     * @return array<SenderWarning>|null
    */
    public function getWarnings(): ?array {
        $val = $this->getBackingStore()->get('warnings');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, SenderWarning::class);
            /** @var array<SenderWarning>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'warnings'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('access', $this->getAccess());
        $writer->writeObjectValue('accountBalance', $this->getAccountBalance());
        $writer->writeCollectionOfObjectValues('features', $this->getFeatures());
        $writer->writeEnumValue('issue', $this->getIssue());
        $writer->writeCollectionOfObjectValues('permissions', $this->getPermissions());
        $writer->writeCollectionOfObjectValues('warnings', $this->getWarnings());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the access property value. Whether an account check found the account, a permission or a feature available.
     * @param ConnectionCheckState|null $value Value to set for the access property.
    */
    public function setAccess(?ConnectionCheckState $value): void {
        $this->getBackingStore()->set('access', $value);
    }

    /**
     * Sets the accountBalance property value. The accountBalance property
     * @param ConnectionAccountBalance|null $value Value to set for the accountBalance property.
    */
    public function setAccountBalance(?ConnectionAccountBalance $value): void {
        $this->getBackingStore()->set('accountBalance', $value);
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the features property value. The features property
     * @param array<ConnectionFeatureCheck>|null $value Value to set for the features property.
    */
    public function setFeatures(?array $value): void {
        $this->getBackingStore()->set('features', $value);
    }

    /**
     * Sets the issue property value. Absent when the check found nothing in the account's way.
     * @param ConnectionCheckIssue|null $value Value to set for the issue property.
    */
    public function setIssue(?ConnectionCheckIssue $value): void {
        $this->getBackingStore()->set('issue', $value);
    }

    /**
     * Sets the permissions property value. The permissions property
     * @param array<ConnectionPermissionCheck>|null $value Value to set for the permissions property.
    */
    public function setPermissions(?array $value): void {
        $this->getBackingStore()->set('permissions', $value);
    }

    /**
     * Sets the warnings property value. What the check found wrong with a setting, by code and property.
     * @param array<SenderWarning>|null $value Value to set for the warnings property.
    */
    public function setWarnings(?array $value): void {
        $this->getBackingStore()->set('warnings', $value);
    }

}
